import { describe, expect, it } from "vitest";
import { headingIds, headingSlug } from "./markdownHeadings";

describe("headingSlug", () => {
  it("makes GitHub-style ids", () => {
    expect(headingSlug("Quick start: screenshots from an AI agent")).toBe(
      "quick-start-screenshots-from-an-ai-agent",
    );
    expect(headingSlug("createAlbum")).toBe("createalbum");
    expect(headingSlug("Error codes")).toBe("error-codes");
  });
});

describe("headingIds", () => {
  it("numbers repeated headings and skips fenced code", () => {
    const markdown = [
      "# imgdd HTTP API", // 1
      "", // 2
      "## `createAlbum`", // 3
      "### Request", // 4
      "```sh", // 5
      "# not a heading", // 6
      "```", // 7
      "## createImages", // 8
      "### Request", // 9
      "### Request", // 10
    ].join("\n");
    expect([...headingIds(markdown)]).toEqual([
      [1, "imgdd-http-api"],
      [3, "createalbum"],
      [4, "request"],
      [8, "createimages"],
      [9, "request-1"],
      [10, "request-2"],
    ]);
  });

  it("only closes a fence with the same marker", () => {
    const markdown = ["````md", "```", "# inside", "````", "# outside"].join(
      "\n",
    );
    expect([...headingIds(markdown)]).toEqual([[5, "outside"]]);
  });
});
