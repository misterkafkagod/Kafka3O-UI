import { displayMessageBytes } from "./displayMessageBytes";

const previewLength = 160;

// previewMessageBytes is the single-line text start of a record's key or value for the result list.
export function previewMessageBytes(base64: string | null): string {
  const text = displayMessageBytes(base64, "text").replace(/\s+/g, " ").trim();
  return text.length > previewLength ? `${text.slice(0, previewLength)}…` : text;
}
