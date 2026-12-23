/// StockTests.cs covers loading a stock file, asking for a quantity and reserving it.

using Microsoft.Extensions.Logging.Abstractions;
using Xunit;

namespace Warehouse.Tests;

/// <summary>
/// Tests of <see cref="Stock"/>, each with a directory of its own for the stock file.
/// </summary>
public sealed class StockTests : IDisposable
{
    private readonly DirectoryInfo _directory = Directory.CreateTempSubdirectory();

    /// <inheritdoc/>
    public void Dispose() => _directory.Delete(recursive: true);

    /// <summary>
    /// Follows one stock from its file through a reservation.
    /// </summary>
    [Fact]
    public void ReservingLowersWhatIsLeft()
    {
        var stock = Stock.Load(WriteStockFile("BOLT-8,120\nNUT-8,0\n"), NullLogger<Stock>.Instance);

        Assert.True(stock.Has("BOLT-8", 120));
        Assert.False(stock.Has("BOLT-8", 121));
        Assert.False(stock.Has("NUT-8", 1));
        Assert.False(stock.Has("WASHER-8", 1));

        Assert.Equal(new Reservation("BOLT-8", 100), stock.Reserve("BOLT-8", 100));
        Assert.True(stock.Has("BOLT-8", 20));
        Assert.False(stock.Has("BOLT-8", 21));
    }

    /// <summary>
    /// Covers each way a line can break the format.
    /// </summary>
    [Theory]
    [InlineData(
        "NUT-8,40\nBOLT-8\n",
        "line 2: expected a product code and a whole quantity separated by a comma, got \"BOLT-8\"")]
    [InlineData(
        ",120\n",
        "line 1: expected a product code and a whole quantity separated by a comma, got \",120\"")]
    [InlineData(
        "BOLT-8,1.5\n",
        "line 1: expected a product code and a whole quantity separated by a comma, got \"BOLT-8,1.5\"")]
    [InlineData(
        "BOLT-8,-1\n",
        "line 1: expected a product code and a whole quantity separated by a comma, got \"BOLT-8,-1\"")]
    [InlineData(
        "BOLT-8,120\nBOLT-8,5\n",
        "line 2: product BOLT-8 is already listed")]
    public void MalformedLineIsNamedByItsNumber(string content, string expected)
    {
        var path = WriteStockFile(content);

        var exception = Assert.Throws<InvalidDataException>(() => Stock.Load(path, NullLogger<Stock>.Instance));

        Assert.Equal($"{path}, {expected}", exception.Message);
    }

    /// <summary>
    /// Covers an error from reading the file.
    /// </summary>
    [Fact]
    public void MissingFileReachesTheCaller()
    {
        var path = Path.Combine(_directory.FullName, "missing.txt");

        Assert.Throws<FileNotFoundException>(() => Stock.Load(path, NullLogger<Stock>.Instance));
    }

    /// <summary>
    /// Returns the path of a new stock file with the given content.
    /// </summary>
    private string WriteStockFile(string content)
    {
        var path = Path.Combine(_directory.FullName, "stock.txt");
        File.WriteAllText(path, content);
        return path;
    }
}
