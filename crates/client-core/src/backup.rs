//! The recovery phrase and what it opens (ADR 0007, contract section 20, Backup and Restore).
//!
//! A project's backup is sealed for a key only the phrase makes. The phrase is twelve words of the standard list
//! with a checksum, made from sixteen random bytes the shell supplies; the key pair is derived from those bytes.
//! Only the public half leaves the app. To restore, the app opens the backup's data key with the private half and
//! seals it again for the box key of the computer that restores. Nothing here is stored: the shell passes the
//! words in each time.

use base64::Engine as _;
use base64::engine::general_purpose::STANDARD;
use bip39::{Language, Mnemonic};
use hpke::aead::ChaCha20Poly1305;
use hpke::kdf::HkdfSha256;
use hpke::kem::X25519HkdfSha256;
use hpke::rand_core::{TryCryptoRng, TryRng};
use hpke::{Deserializable, Kem, OpModeR, OpModeS, Serializable};
use sha2::{Digest, Sha256};
use std::convert::Infallible;

/// How many words a phrase has.
pub const WORDS: usize = 12;

/// Sets the key derived from a phrase apart from any other use of the same bytes.
const KEY_DOMAIN: &[u8] = b"backup-key-v1\n";

/// Why a phrase or a backup's key was not taken.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum BackupError {
    /// The words are not twelve words of the list with a right checksum.
    BadPhrase,
    /// The random bytes handed in are too few.
    BadRandom,
    /// A key is not a key.
    BadKey,
    /// These words do not open the backup.
    WrongPhrase,
}

impl std::fmt::Display for BackupError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(match self {
            Self::BadPhrase => "the recovery phrase is not twelve words of the list",
            Self::BadRandom => "too few random bytes",
            Self::BadKey => "a key does not parse",
            Self::WrongPhrase => "these words do not open the backup",
        })
    }
}
impl std::error::Error for BackupError {}

/// Lower case, single spaces: how a phrase is compared and shown.
fn tidy(words: &str) -> String {
    words
        .split_whitespace()
        .map(str::to_lowercase)
        .collect::<Vec<_>>()
        .join(" ")
}

fn parse(words: &str) -> Result<Mnemonic, BackupError> {
    let m = Mnemonic::parse_in_normalized(Language::English, &tidy(words))
        .map_err(|_| BackupError::BadPhrase)?;
    if m.word_count() == WORDS {
        Ok(m)
    } else {
        Err(BackupError::BadPhrase)
    }
}

/// A new phrase from sixteen random bytes of the platform's secure generator.
pub fn phrase_new(random: &[u8]) -> Result<String, BackupError> {
    if random.len() != 16 {
        return Err(BackupError::BadRandom);
    }
    let m =
        Mnemonic::from_entropy_in(Language::English, random).map_err(|_| BackupError::BadRandom)?;
    Ok(m.words().collect::<Vec<_>>().join(" "))
}

/// Whether the words are a whole phrase: twelve words of the list whose checksum is right.
pub fn phrase_ok(words: &str) -> bool {
    parse(words).is_ok()
}

/// Up to three words of the list that start with the letters typed, for the bar above the keyboard.
pub fn phrase_suggest(prefix: &str) -> Vec<String> {
    let prefix = prefix.trim().to_lowercase();
    if prefix.is_empty() {
        return Vec::new();
    }
    Language::English
        .words_by_prefix(&prefix)
        .iter()
        .take(3)
        .map(|w| (*w).to_owned())
        .collect()
}

type Pair = (
    <X25519HkdfSha256 as Kem>::PrivateKey,
    <X25519HkdfSha256 as Kem>::PublicKey,
);

fn pair(words: &str) -> Result<Pair, BackupError> {
    let m = parse(words)?;
    let mut ikm = KEY_DOMAIN.to_vec();
    let (entropy, len) = m.to_entropy_array();
    ikm.extend_from_slice(&entropy[..len]);
    Ok(X25519HkdfSha256::derive_keypair(&ikm))
}

/// The public half of the key a phrase makes, base64: what `backup.key_set` takes.
pub fn public_key(words: &str) -> Result<String, BackupError> {
    Ok(STANDARD.encode(pair(words)?.1.to_bytes()))
}

/// A sealed message is the sender's share (32 bytes) and the sealed text.
fn split(sealed: &[u8]) -> Result<(<X25519HkdfSha256 as Kem>::EncappedKey, &[u8]), BackupError> {
    if sealed.len() <= 32 {
        return Err(BackupError::BadKey);
    }
    let (enc, text) = sealed.split_at(32);
    Ok((
        Deserializable::from_bytes(enc).map_err(|_| BackupError::BadKey)?,
        text,
    ))
}

/// Opens a backup's data key with the phrase and seals it for the computer that restores (`backup.restore`).
/// `sealed_key` is `Backup.sealed_key`, `box_key` the computer's `BoxKey.key`, and `random` thirty-two random bytes
/// of the platform's secure generator. Words that do not open the backup are [`BackupError::WrongPhrase`].
pub fn restore_key(
    words: &str,
    project: &str,
    machine: &str,
    sealed_key: &[u8],
    box_key: &[u8],
    random: &[u8],
) -> Result<Vec<u8>, BackupError> {
    if random.len() != 32 {
        return Err(BackupError::BadRandom);
    }
    let (sk, _) = pair(words)?;
    let (enc, text) = split(sealed_key)?;
    let data = hpke::single_shot_open::<ChaCha20Poly1305, HkdfSha256, X25519HkdfSha256>(
        &OpModeR::Base,
        &sk,
        &enc,
        format!("project-backup-v1\n{project}").as_bytes(),
        text,
        &[],
    )
    .map_err(|_| BackupError::WrongPhrase)?;
    let to = <X25519HkdfSha256 as Kem>::PublicKey::from_bytes(box_key)
        .map_err(|_| BackupError::BadKey)?;
    let (enc, text) =
        hpke::single_shot_seal_with_rng::<ChaCha20Poly1305, HkdfSha256, X25519HkdfSha256>(
            &OpModeS::Base,
            &to,
            format!("backup-restore-v1\n{project}\n{machine}").as_bytes(),
            &data,
            &[],
            &mut Stretch::new(random),
        )
        .map_err(|_| BackupError::BadKey)?;
    let mut out = enc.to_bytes().to_vec();
    out.extend_from_slice(&text);
    Ok(out)
}

/// Whether the phrase opens a backup's data key, without sealing it for anyone.
pub fn opens(words: &str, project: &str, sealed_key: &[u8]) -> bool {
    let Ok((sk, _)) = pair(words) else {
        return false;
    };
    let Ok((enc, text)) = split(sealed_key) else {
        return false;
    };
    hpke::single_shot_open::<ChaCha20Poly1305, HkdfSha256, X25519HkdfSha256>(
        &OpModeR::Base,
        &sk,
        &enc,
        format!("project-backup-v1\n{project}").as_bytes(),
        text,
        &[],
    )
    .is_ok()
}

/// Random bytes for one sealing, stretched from the thirty-two the shell supplied: the core has no generator of its
/// own, so it runs the same in a browser and on a phone.
struct Stretch {
    seed: [u8; 32],
    block: [u8; 32],
    used: usize,
    count: u64,
}

impl Stretch {
    fn new(random: &[u8]) -> Self {
        let mut seed = [0; 32];
        seed.copy_from_slice(&random[..32]);
        Self {
            seed,
            block: [0; 32],
            used: 32,
            count: 0,
        }
    }
}

impl TryRng for Stretch {
    type Error = Infallible;

    fn try_next_u32(&mut self) -> Result<u32, Infallible> {
        let mut b = [0; 4];
        self.try_fill_bytes(&mut b)?;
        Ok(u32::from_le_bytes(b))
    }

    fn try_next_u64(&mut self) -> Result<u64, Infallible> {
        let mut b = [0; 8];
        self.try_fill_bytes(&mut b)?;
        Ok(u64::from_le_bytes(b))
    }

    fn try_fill_bytes(&mut self, dst: &mut [u8]) -> Result<(), Infallible> {
        for d in dst {
            if self.used == 32 {
                let mut h = Sha256::new();
                h.update(b"backup-seal-v1\n");
                h.update(self.seed);
                h.update(self.count.to_le_bytes());
                self.block.copy_from_slice(&h.finalize());
                self.count += 1;
                self.used = 0;
            }
            *d = self.block[self.used];
            self.used += 1;
        }
        Ok(())
    }
}

impl TryCryptoRng for Stretch {}
