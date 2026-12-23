// stock.test.ts covers loading a stock file, asking for a quantity and reserving it.

import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { Stock } from "./stock.js";

describe("Stock", () => {
  let directory: string;
  let path: string;

  beforeEach(async () => {
    directory = await mkdtemp(join(tmpdir(), "stock-"));
    path = join(directory, "stock.txt");
  });

  afterEach(async () => {
    await rm(directory, { recursive: true, force: true });
  });

  it("lowers what is left by the reserved quantity", async () => {
    await writeFile(path, "BOLT-8,120\nNUT-8,0\n");
    const stock = await Stock.load(path);

    expect(stock.has("BOLT-8", 120)).toBe(true);
    expect(stock.has("BOLT-8", 121)).toBe(false);
    expect(stock.has("NUT-8", 1)).toBe(false);
    expect(stock.has("WASHER-8", 1)).toBe(false);

    expect(stock.reserve("BOLT-8", 100)).toEqual({ product: "BOLT-8", quantity: 100 });
    expect(stock.has("BOLT-8", 20)).toBe(true);
    expect(stock.has("BOLT-8", 21)).toBe(false);
  });

  it.each([
    {
      name: "a line without a comma",
      content: "NUT-8,40\nBOLT-8\n",
      want: 'line 2: expected a product code and a whole quantity separated by a comma, got "BOLT-8"',
    },
    {
      name: "a line without a product code",
      content: ",120\n",
      want: 'line 1: expected a product code and a whole quantity separated by a comma, got ",120"',
    },
    {
      name: "a fractional quantity",
      content: "BOLT-8,1.5\n",
      want: 'line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,1.5"',
    },
    {
      name: "a negative quantity",
      content: "BOLT-8,-1\n",
      want: 'line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,-1"',
    },
    {
      name: "a quantity too large to hold exactly",
      content: "BOLT-8,9007199254740993\n",
      want: 'line 1: expected a product code and a whole quantity separated by a comma, got "BOLT-8,9007199254740993"',
    },
    {
      name: "a product listed twice",
      content: "BOLT-8,120\nBOLT-8,5\n",
      want: "line 2: product BOLT-8 is already listed",
    },
  ])("names the line number of $name", async ({ content, want }) => {
    await writeFile(path, content);

    await expect(Stock.load(path)).rejects.toThrow(new Error(`${path}, ${want}`));
  });

  it("passes on the error for a missing file", async () => {
    await expect(Stock.load(path)).rejects.toMatchObject({ code: "ENOENT" });
  });
});
