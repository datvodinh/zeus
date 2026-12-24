import type { Mood } from "../../components/glass/index.ts";

export const hello: { mood: Mood; title: string; words: string } = {
  mood: "hello",
  title: "Hi, I’m Mochi",
  words: "I run your agents on your own machines.",
};

export const canPasskey = () => typeof window.PublicKeyCredential === "function";

export const noPasskeyHere =
  "This browser can’t use a passkey. Open this page in a current Chrome, Safari, Edge or Firefox: on a computer that keeps no passkeys they offer to keep it on your phone, with a QR code.";
