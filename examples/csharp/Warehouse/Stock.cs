/// Stock.cs loads the stock of a warehouse from a text file and reserves products from it.

using System.Globalization;
using Microsoft.Extensions.Logging;

namespace Warehouse;

/// <summary>
/// A quantity of one product that has been taken out of the stock.
/// </summary>
public sealed record Reservation(string Product, int Quantity);

/// <summary>
/// What a warehouse has left of each product.
/// An instance is not safe for concurrent use.
/// </summary>
public sealed class Stock
{
    private readonly Dictionary<string, int> _quantities;

    /// <summary>
    /// Starts out with the given quantities, by product code.
    /// </summary>
    private Stock(Dictionary<string, int> quantities)
    {
        _quantities = quantities;
    }

    /// <summary>
    /// Returns the stock listed in a text file.
    /// Each line holds one item, a product code and a whole quantity separated by a comma, such as "BOLT-8,120",
    /// and no product is listed twice.
    /// It throws <see cref="InvalidDataException"/>, naming the line number, for a line that breaks this,
    /// and <see cref="IOException"/> or <see cref="UnauthorizedAccessException"/> for a file that cannot be read.
    /// </summary>
    public static Stock Load(string path, ILogger<Stock> logger)
    {
        var quantities = new Dictionary<string, int>();
        foreach (var (index, line) in File.ReadLines(path).Index())
        {
            if (!TryParseItem(line, out var product, out var quantity))
            {
                throw new InvalidDataException(
                    $"{path}, line {index + 1}: "
                    + $"expected a product code and a whole quantity separated by a comma, got \"{line}\"");
            }

            if (!quantities.TryAdd(product, quantity))
            {
                throw new InvalidDataException($"{path}, line {index + 1}: product {product} is already listed");
            }
        }

        logger.LogInformation("Loaded {ProductCount} products from {Path}", quantities.Count, path);
        return new Stock(quantities);
    }

    /// <summary>
    /// Tells whether at least the given quantity of a product is in stock.
    /// A product that was never listed counts as sold out.
    /// </summary>
    public bool Has(string product, int quantity) => _quantities.GetValueOrDefault(product) >= quantity;

    /// <summary>
    /// Takes a quantity of a product out of the stock and returns the reservation.
    /// The stock must hold at least that quantity.
    /// </summary>
    public Reservation Reserve(string product, int quantity)
    {
        _quantities[product] = _quantities.GetValueOrDefault(product) - quantity;
        return new Reservation(product, quantity);
    }

    /// <summary>
    /// Tells whether a line has the form "BOLT-8,120", and gives the product code and the quantity it holds.
    /// </summary>
    private static bool TryParseItem(string line, out string product, out int quantity)
    {
        var fields = line.Split(',');
        product = fields[0];
        quantity = 0;
        return fields.Length == 2
            && product.Length > 0
            && int.TryParse(fields[1], NumberStyles.None, CultureInfo.InvariantCulture, out quantity);
    }
}
