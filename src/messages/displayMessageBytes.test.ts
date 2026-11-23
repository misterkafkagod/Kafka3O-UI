import { describe, expect, it } from "vitest";
import { displayMessageBytes } from "./displayMessageBytes";

describe("displayMessageBytes", () => {
  it("names null and empty bytes", () => {
    expect(displayMessageBytes(null, "text")).toBe("(null)");
    expect(displayMessageBytes(null, "base64")).toBe("(null)");
    expect(displayMessageBytes("", "text")).toBe("(empty)");
    expect(displayMessageBytes("", "base64")).toBe("(empty)");
  });

  it("decodes UTF-8 text or keeps the base64", () => {
    const base64 = btoa(String.fromCharCode(...new TextEncoder().encode("pedido-ç")));
    expect(displayMessageBytes(base64, "text")).toBe("pedido-ç");
    expect(displayMessageBytes(base64, "base64")).toBe(base64);
  });
});
