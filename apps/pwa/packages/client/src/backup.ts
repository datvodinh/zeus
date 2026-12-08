// The recovery phrase (client-core `backup`): twelve words, the key they make, and the key a restore sends.
// Call after loadCore(). The words are never stored: the caller passes them in and lets them go.
import {
  backupOpens,
  backupPublicKey,
  backupRestoreKey,
  phraseNew,
  phraseOk,
  phraseSuggest,
} from "../wasm/core.js";

const random = (n: number) => crypto.getRandomValues(new Uint8Array(n));

export const phrase = {
  /** A new phrase, from the browser's secure generator. */
  make: (): string => phraseNew(random(16)),
  /** Whether the words are a whole phrase: twelve words of the list with a right checksum. */
  ok: (words: string): boolean => phraseOk(words),
  /** Up to three words of the list that start with the letters typed. */
  suggest: (prefix: string): string[] => phraseSuggest(prefix),
  /** The public half of the key the phrase makes, base64: what `backup.key_set` takes. */
  publicKey: (words: string): string => backupPublicKey(words),
  /** Whether the phrase opens a backup's data key. */
  opens: (words: string, project: string, sealedKey: Uint8Array): boolean =>
    backupOpens(words, project, sealedKey),
  /** A backup's data key, opened with the phrase and sealed for the computer that restores. */
  restoreKey: (
    words: string,
    project: string,
    machine: string,
    sealedKey: Uint8Array,
    boxKey: Uint8Array,
  ): Uint8Array => backupRestoreKey(words, project, machine, sealedKey, boxKey, random(32)),
};
