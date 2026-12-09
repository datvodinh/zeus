// Stands in for packages/client/wasm/core.js under Vitest: the module loads, and any call into the core fails loudly.
const absent = (name: string) => (): never => {
  throw new Error(`${name}: the wasm core is not loaded in tests; fake the client instead`);
};

export default function init(): Promise<void> {
  return Promise.resolve();
}

export function Core(): never {
  return absent("Core")();
}

export const backupOpens = absent("backupOpens");
export const backupPublicKey = absent("backupPublicKey");
export const backupRestoreKey = absent("backupRestoreKey");
export const phraseNew = absent("phraseNew");
export const phraseOk = absent("phraseOk");
export const phraseSuggest = absent("phraseSuggest");
