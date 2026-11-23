import { describe, expect, it } from "vitest";
import { previewMessageBytes } from "./previewMessageBytes";

describe("previewMessageBytes", () => {
  it("keeps null and empty names", () => {
    expect(previewMessageBytes(null)).toBe("(null)");
    expect(previewMessageBytes("")).toBe("(empty)");
  });

  it("puts the text on one line", () => {
    expect(previewMessageBytes(btoa('{\n  "id": 42,\n\t"status": "PAID"\n}\n'))).toBe('{ "id": 42, "status": "PAID" }');
  });

  it("cuts long text at 160 characters", () => {
    expect(previewMessageBytes(btoa("a".repeat(160)))).toBe("a".repeat(160));
    expect(previewMessageBytes(btoa("b".repeat(161)))).toBe(`${"b".repeat(160)}…`);
  });
});
