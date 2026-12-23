// stock.ts loads the stock of a warehouse from a text file and reserves products from it.

import { readFile } from "node:fs/promises";

/** A quantity of one product that has been taken out of the stock. */
export interface Reservation {
  readonly product: string;
  readonly quantity: number;
}

/** What a warehouse has left of each product. */
export class Stock {
  /** The quantity left, by product code. */
  readonly #quantities: Map<string, number>;

  /** Starts out with the given quantities, by product code. */
  private constructor(quantities: Map<string, number>) {
    this.#quantities = quantities;
  }

  /**
   * Loads the stock listed in the text file at `path`.
   * Each line holds one item, a product code and a whole quantity separated by a comma, such as `BOLT-8,120`,
   * no quantity is above `Number.MAX_SAFE_INTEGER`, and no product is listed twice.
   * It rejects with an error that names the line number for a line that breaks this,
   * and with the file system's own error for a file that cannot be read.
   */
  static async load(path: string): Promise<Stock> {
    const lines = splitLines(await readFile(path, "utf8"));

    const quantities = new Map<string, number>();
    for (const [index, line] of lines.entries()) {
      const item = parseItem(line);
      if (item === undefined) {
        throw new Error(
          `${path}, line ${index + 1}: ` +
            `expected a product code and a whole quantity separated by a comma, got "${line}"`,
        );
      }
      if (quantities.has(item.product)) {
        throw new Error(`${path}, line ${index + 1}: product ${item.product} is already listed`);
      }
      quantities.set(item.product, item.quantity);
    }

    console.info(`Loaded ${quantities.size} products from ${path}`);
    return new Stock(quantities);
  }

  /**
   * Reports whether at least `quantity` of `product` is in stock.
   * A product that was never listed counts as sold out.
   */
  has(product: string, quantity: number): boolean {
    return this.#quantityLeft(product) >= quantity;
  }

  /**
   * Takes `quantity` of `product` out of the stock and returns the reservation.
   * The stock must hold at least that quantity.
   */
  reserve(product: string, quantity: number): Reservation {
    this.#quantities.set(product, this.#quantityLeft(product) - quantity);
    return { product, quantity };
  }

  /** Returns what is left of `product`, which is 0 for one that was never listed. */
  #quantityLeft(product: string): number {
    return this.#quantities.get(product) ?? 0;
  }
}

/** Returns the lines of `text` without their line endings. */
function splitLines(text: string): string[] {
  const lines = text.split(/\r?\n/);
  // The newline that ends the last line leaves an empty string behind it, which is no line of the file.
  if (lines.at(-1) === "") {
    lines.pop();
  }
  return lines;
}

/**
 * Returns the item a line such as `BOLT-8,120` holds.
 * It returns `undefined` for a line of any other form, or with a quantity above `Number.MAX_SAFE_INTEGER`.
 */
function parseItem(line: string): { product: string; quantity: number } | undefined {
  const match = /^([^,]+),(\d+)$/.exec(line);
  if (match === null) {
    return undefined;
  }
  const [, product] = match;
  const quantity = Number(match[2]);
  if (!Number.isSafeInteger(quantity)) {
    return undefined;
  }
  return { product, quantity };
}
