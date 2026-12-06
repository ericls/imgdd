import { describe, expect, it } from "vitest";
import { durationParts } from "./expiry";

describe("durationParts", () => {
  it("uses the largest whole unit", () => {
    expect(durationParts(7 * 86400)).toEqual({ unit: "days", count: 7 });
    expect(durationParts(3600)).toEqual({ unit: "hours", count: 1 });
    expect(durationParts(36 * 3600)).toEqual({ unit: "hours", count: 36 });
    expect(durationParts(90)).toEqual({ unit: "minutes", count: 2 });
    expect(durationParts(60)).toEqual({ unit: "minutes", count: 1 });
  });
});
