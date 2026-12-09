use super::*;

/// The BIP39 test vectors for sixteen bytes of 0x00, 0x7f and 0xff.
const ZEROS: &str =
    "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about";
const SEVENS: &str = "legal winner thank year wave sausage worth useful legal winner thank yellow";
const ONES: &str = "zoo zoo zoo zoo zoo zoo zoo zoo zoo zoo zoo wrong";

const DATA_KEY: &[u8] = b"0123456789abcdef0123456789abcdef";

/// A data key sealed for a phrase the way the daemon seals a backup's key.
fn sealed_for(words: &str, project: &str) -> Vec<u8> {
    let (_, pk) = pair(words).expect("a whole phrase");
    let (enc, text) =
        hpke::single_shot_seal_with_rng::<ChaCha20Poly1305, HkdfSha256, X25519HkdfSha256>(
            &OpModeS::Base,
            &pk,
            format!("project-backup-v1\n{project}").as_bytes(),
            DATA_KEY,
            &[],
            &mut Stretch::new(&[9; 32]),
        )
        .expect("sealing");
    let mut out = enc.to_bytes().to_vec();
    out.extend_from_slice(&text);
    out
}

/// A restoring computer's box key pair: the private half and the public bytes it publishes.
fn box_pair() -> (<X25519HkdfSha256 as Kem>::PrivateKey, Vec<u8>) {
    let (sk, pk) = X25519HkdfSha256::derive_keypair(b"a computer's box key for tests!!");
    (sk, pk.to_bytes().to_vec())
}

#[test]
fn a_new_phrase_is_the_twelve_words_of_its_sixteen_bytes() {
    for (random, words) in [
        ([0x00; 16], ZEROS),
        ([0x7f; 16], SEVENS),
        ([0xff; 16], ONES),
    ] {
        let got = phrase_new(&random).expect("sixteen bytes make a phrase");
        assert_eq!(got, words);
        assert_eq!(got.split(' ').count(), WORDS);
        assert!(phrase_ok(&got));
    }
}

#[test]
fn a_new_phrase_refuses_any_other_number_of_random_bytes() {
    for len in [0, 1, 15, 17, 20, 32, 4096] {
        assert_eq!(
            phrase_new(&vec![7; len]),
            Err(BackupError::BadRandom),
            "{len} bytes"
        );
    }
}

#[test]
fn a_phrase_is_read_whatever_its_case_and_spacing() {
    let messy = format!("  {}\n", ZEROS.to_uppercase().replace(' ', " \t "));
    assert!(phrase_ok(&messy));
    assert_eq!(public_key(&messy), public_key(ZEROS));
}

#[test]
fn words_that_are_not_a_whole_phrase_are_refused() {
    let twenty_four = [
        "abandon abandon abandon abandon abandon abandon abandon abandon",
        "abandon abandon abandon abandon abandon abandon abandon abandon",
        "abandon abandon abandon abandon abandon abandon abandon art",
    ]
    .join(" ");
    let eleven = ZEROS.rsplit_once(' ').map_or("", |(head, _)| head);
    let cases = [
        ("nothing", ""),
        ("spaces only", "   "),
        ("eleven words", eleven),
        (
            "a wrong checksum",
            "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon",
        ),
        (
            "a word off the list",
            "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon zzzz",
        ),
        ("a right phrase of twenty-four words", twenty_four.as_str()),
        ("not words", "\u{0}\u{1f600} 12345 ~~~"),
    ];
    for (name, words) in cases {
        assert!(!phrase_ok(words), "{name}");
        assert_eq!(public_key(words), Err(BackupError::BadPhrase), "{name}");
    }
}

#[test]
fn a_very_long_input_is_refused_without_a_panic() {
    let long = "abandon ".repeat(100_000);
    assert!(!phrase_ok(&long));
}

#[test]
fn suggestions_are_the_first_three_list_words_with_the_prefix() {
    let cases: [(&str, &[&str]); 8] = [
        ("ab", &["abandon", "ability", "able"]),
        ("  AB ", &["abandon", "ability", "able"]),
        ("zoo", &["zoo"]),
        ("abs", &["absent", "absorb", "abstract"]),
        ("zzz", &[]),
        ("", &[]),
        ("   ", &[]),
        ("ab an", &[]),
    ];
    for (prefix, want) in cases {
        assert_eq!(phrase_suggest(prefix), want, "prefix {prefix:?}");
    }
}

#[test]
fn a_suggestion_list_never_has_more_than_three_words() {
    for c in 'a'..='z' {
        let got = phrase_suggest(&c.to_string());
        assert!(got.len() <= 3, "{c}: {got:?}");
        assert!(got.iter().all(|w| w.starts_with(c)), "{c}: {got:?}");
    }
}

#[test]
fn a_phrase_always_makes_the_same_public_key_and_another_phrase_another() {
    let a = public_key(ZEROS).expect("a whole phrase");
    assert_eq!(public_key(ZEROS).expect("a whole phrase"), a);
    let raw = STANDARD.decode(&a).expect("the key is base64");
    assert_eq!(raw.len(), 32);
    let b = public_key(SEVENS).expect("a whole phrase");
    assert_ne!(a, b);
}

#[test]
fn the_phrase_a_key_was_sealed_for_opens_it() {
    let sealed = sealed_for(ZEROS, "p1");
    assert!(opens(ZEROS, "p1", &sealed));
    assert!(opens(&ZEROS.to_uppercase(), "p1", &sealed));
}

#[test]
fn a_key_does_not_open_for_another_phrase_project_or_changed_bytes() {
    let sealed = sealed_for(ZEROS, "p1");
    assert!(!opens(SEVENS, "p1", &sealed), "another phrase");
    assert!(!opens(ZEROS, "p2", &sealed), "another project");
    assert!(!opens("not a phrase", "p1", &sealed), "no phrase at all");
    for at in [0, 31, 32, sealed.len() - 1] {
        let mut bent = sealed.clone();
        bent[at] ^= 1;
        assert!(!opens(ZEROS, "p1", &bent), "byte {at} changed");
    }
    for len in [0, 1, 31, 32, 33, sealed.len() - 1] {
        assert!(!opens(ZEROS, "p1", &sealed[..len]), "cut to {len} bytes");
    }
    let mut longer = sealed;
    longer.extend_from_slice(&[0; 1024]);
    assert!(!opens(ZEROS, "p1", &longer), "bytes added");
}

#[test]
fn a_restored_key_opens_only_for_the_computer_project_and_machine_it_was_sealed_for() {
    let sealed = sealed_for(ZEROS, "p1");
    let (box_secret, box_public) = box_pair();
    let out = restore_key(ZEROS, "p1", "m1", &sealed, &box_public, &[3; 32]).expect("restoring");
    let (enc, text) = split(&out).expect("a share and the sealed key");
    let open = |info: &str| {
        hpke::single_shot_open::<ChaCha20Poly1305, HkdfSha256, X25519HkdfSha256>(
            &OpModeR::Base,
            &box_secret,
            &enc,
            info.as_bytes(),
            text,
            &[],
        )
    };
    assert_eq!(
        open("backup-restore-v1\np1\nm1").expect("the computer opens it"),
        DATA_KEY
    );
    assert!(
        open("backup-restore-v1\np1\nm2").is_err(),
        "another machine"
    );
    assert!(
        open("backup-restore-v1\np2\nm1").is_err(),
        "another project"
    );
    assert_ne!(out, sealed, "the key is sealed again, not passed on");
}

#[test]
fn restoring_is_the_same_for_the_same_random_bytes_and_differs_for_others() {
    let sealed = sealed_for(ZEROS, "p1");
    let (_, box_public) = box_pair();
    let a = restore_key(ZEROS, "p1", "m1", &sealed, &box_public, &[3; 32]);
    let b = restore_key(ZEROS, "p1", "m1", &sealed, &box_public, &[3; 32]);
    let c = restore_key(ZEROS, "p1", "m1", &sealed, &box_public, &[4; 32]);
    assert!(a.is_ok());
    assert_eq!(a, b);
    assert_ne!(a, c);
}

/// A name, the words, project, sealed key, box key and random bytes handed in, and the refusal expected.
type Refusal<'a> = (
    &'a str,
    &'a str,
    &'a str,
    &'a [u8],
    &'a [u8],
    &'a [u8],
    BackupError,
);

#[test]
fn restoring_refuses_each_bad_input_with_its_own_error() {
    let sealed = sealed_for(ZEROS, "p1");
    let (_, box_public) = box_pair();
    let good = [3_u8; 32];
    let mut bent = sealed.clone();
    let last = bent.len() - 1;
    bent[last] ^= 1;
    let cases: [Refusal<'_>; 12] = [
        (
            "no random bytes",
            ZEROS,
            "p1",
            &sealed,
            &box_public,
            &[],
            BackupError::BadRandom,
        ),
        (
            "31 random bytes",
            ZEROS,
            "p1",
            &sealed,
            &box_public,
            &good[..31],
            BackupError::BadRandom,
        ),
        (
            "33 random bytes",
            ZEROS,
            "p1",
            &sealed,
            &box_public,
            &[3; 33],
            BackupError::BadRandom,
        ),
        (
            "random is checked first",
            "nope",
            "p1",
            &[],
            &[],
            &[],
            BackupError::BadRandom,
        ),
        (
            "not a phrase",
            "nope",
            "p1",
            &sealed,
            &box_public,
            &good,
            BackupError::BadPhrase,
        ),
        (
            "an empty sealed key",
            ZEROS,
            "p1",
            &[],
            &box_public,
            &good,
            BackupError::BadKey,
        ),
        (
            "a share and nothing sealed",
            ZEROS,
            "p1",
            &sealed[..32],
            &box_public,
            &good,
            BackupError::BadKey,
        ),
        (
            "another phrase",
            SEVENS,
            "p1",
            &sealed,
            &box_public,
            &good,
            BackupError::WrongPhrase,
        ),
        (
            "another project",
            ZEROS,
            "p2",
            &sealed,
            &box_public,
            &good,
            BackupError::WrongPhrase,
        ),
        (
            "changed sealed bytes",
            ZEROS,
            "p1",
            &bent,
            &box_public,
            &good,
            BackupError::WrongPhrase,
        ),
        (
            "a short box key",
            ZEROS,
            "p1",
            &sealed,
            &box_public[..31],
            &good,
            BackupError::BadKey,
        ),
        (
            "no box key",
            ZEROS,
            "p1",
            &sealed,
            &[],
            &good,
            BackupError::BadKey,
        ),
    ];
    for (name, words, project, sealed_key, box_key, random, want) in cases {
        assert_eq!(
            restore_key(words, project, "m1", sealed_key, box_key, random),
            Err(want),
            "{name}"
        );
    }
}

#[test]
fn every_refusal_has_its_own_message() {
    let all = [
        BackupError::BadPhrase,
        BackupError::BadRandom,
        BackupError::BadKey,
        BackupError::WrongPhrase,
    ];
    let texts: std::collections::HashSet<String> = all.iter().map(ToString::to_string).collect();
    assert_eq!(texts.len(), all.len());
    assert!(texts.iter().all(|t| !t.is_empty()));
}

#[test]
fn stretched_bytes_depend_only_on_the_seed_not_on_how_they_are_asked_for() {
    let mut whole = [0_u8; 100];
    let Ok(()) = Stretch::new(&[5; 32]).try_fill_bytes(&mut whole);

    let mut pieces = Vec::new();
    let mut s = Stretch::new(&[5; 32]);
    let Ok(n) = s.try_next_u32();
    pieces.extend_from_slice(&n.to_le_bytes());
    let Ok(n) = s.try_next_u64();
    pieces.extend_from_slice(&n.to_le_bytes());
    let mut rest = [0_u8; 88];
    let Ok(()) = s.try_fill_bytes(&mut rest);
    pieces.extend_from_slice(&rest);
    assert_eq!(pieces, whole);

    let mut other = [0_u8; 100];
    let Ok(()) = Stretch::new(&[6; 32]).try_fill_bytes(&mut other);
    assert_ne!(other, whole);
    assert_ne!(whole[..32], whole[32..64], "each block is new bytes");
}
