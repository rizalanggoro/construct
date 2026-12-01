import { describe, expect, it } from "vitest";
import { formatDecimal, formatRupiah } from "./utils";

describe("formatDecimal", () => {
  it("formatDecimal_NullValue_ReturnsTwoDecimalZero", () => {
    expect(formatDecimal(null)).toBe("0,00");
  });

  it("formatDecimal_IntegerValue_ReturnsTwoDecimals", () => {
    expect(formatDecimal(6)).toBe("6,00");
  });

  it("formatDecimal_CommaDecimalString_ReturnsTwoDecimals", () => {
    expect(formatDecimal("1,5")).toBe("1,50");
  });

  it("formatDecimal_InvalidValue_ReturnsTwoDecimalZero", () => {
    expect(formatDecimal("abc")).toBe("0,00");
  });
});

describe("formatRupiah", () => {
  it("formatRupiah_NullValue_ReturnsCurrencyZero", () => {
    expect(formatRupiah(null)).toContain("Rp");
    expect(formatRupiah(null)).toContain("0");
  });

  it("formatRupiah_IntegerValue_ReturnsCurrencyWithoutDecimals", () => {
    const result = formatRupiah(1500000);
    expect(result).toContain("Rp");
    expect(result).toContain("1.500.000");
    expect(result).not.toContain(",");
  });
});
