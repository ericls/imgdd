// Heading ids the way GitHub makes them, which is what links inside the
// markdown (such as its table of contents) point to: lowercase, punctuation
// removed, spaces turned into hyphens, and "-1", "-2"... added to repeats.
export function headingSlug(text: string): string {
  return text
    .toLowerCase()
    .trim()
    .replace(/[^\p{L}\p{N}\s_-]/gu, "")
    .replace(/\s/g, "-");
}

const HEADING = /^ {0,3}(#{1,6})\s+(.*?)(?:\s+#+)?\s*$/;
const FENCE = /^ {0,3}(`{3,}|~{3,})/;

// Returns the id of each ATX heading in markdown, by its line number
// (counted from 1, as markdown parsers report positions). Lines inside
// fenced code blocks are skipped, so a shell comment is not a heading.
export function headingIds(markdown: string): Map<number, string> {
  const ids = new Map<number, string>();
  const seen = new Map<string, number>();
  let fence: string | undefined;
  markdown.split("\n").forEach((line, index) => {
    const fenceMatch = FENCE.exec(line);
    if (fenceMatch) {
      const marker = fenceMatch[1];
      if (fence === undefined) fence = marker;
      else if (marker[0] === fence[0] && marker.length >= fence.length)
        fence = undefined;
      return;
    }
    if (fence !== undefined) return;
    const match = HEADING.exec(line);
    if (!match) return;
    // Inline code and emphasis markers are not part of the heading's text.
    const base = headingSlug(match[2].replace(/[`*_]/g, ""));
    const count = seen.get(base) ?? 0;
    seen.set(base, count + 1);
    ids.set(index + 1, count === 0 ? base : `${base}-${count}`);
  });
  return ids;
}
