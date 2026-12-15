import { describe, expect, it } from "vitest";

import { formatDate, formatPercent, formatRub } from "./format";

describe("format helpers", () => {
  it("formats dates as DD.MM.YYYY", () => {
    expect(formatDate("2026-09-17")).toBe("17.09.2026");
    expect(formatDate(null)).toBe("—");
  });

  it("formats rubles with the currency sign", () => {
    expect(formatRub("1260000.00")).toBe("1\u00a0260\u00a0000 ₽");
    expect(formatRub(98000)).toBe("98\u00a0000 ₽");
    expect(formatRub(null)).toBe("—");
  });

  it("formats percent with a comma", () => {
    expect(formatPercent(0.1232)).toBe("12,3%");
    expect(formatPercent(null)).toBe("—");
  });
});
