import { formatMessageValue } from "./formatMessageValue";

export type MessageBytesFormat = "text" | "base64";

// displayMessageBytes shows a record's base64 key, value or header value as UTF-8 text or unchanged base64.
export function displayMessageBytes(base64: string | null, format: MessageBytesFormat): string {
  if (base64 === null) {
    return "(null)";
  }
  return formatMessageValue(base64, format).value || "(empty)";
}
