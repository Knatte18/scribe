// StockTests.cs covers loading a stock file, asking for a quantity and reserving it.

using Microsoft.Extensions.Logging.Abstractions;
using Xunit;

namespace Warehouse.Tests;

public sealed class StockTests : IDisposable
{
    private readonly DirectoryInfo _directory = Directory.CreateTempSubdirectory();

    /// <inheritdoc/>
    public void Dispose() => _directory.Delete(recursive: true);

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

    [Theory]
    [InlineData("NUT-8,40\nBOLT-8,-1\n", "line 2:")]
    [InlineData("BOLT-8,120\nBOLT-8,5\n", "line 2:")]
    public void MalformedLineIsNamedByItsNumber(string content, string expected)
    {
        var path = WriteStockFile(content);

        var exception = Assert.Throws<InvalidDataException>(() => Stock.Load(path, NullLogger<Stock>.Instance));

        Assert.Contains(expected, exception.Message);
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
