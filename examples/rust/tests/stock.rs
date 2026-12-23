//! Covers loading a stock file, asking for a quantity and reserving it.

use std::error::Error;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

use warehouse::{LoadError, Reservation, Stock};

#[test]
fn reserving_lowers_what_is_left() -> Result<(), Box<dyn Error>> {
    let directory = make_empty_directory("reserving_lowers_what_is_left")?;
    let path = directory.join("stock.txt");
    fs::write(&path, "BOLT-8,120\nNUT-8,0\n")?;
    let mut stock = Stock::load(&path)?;

    assert!(stock.has("BOLT-8", 120));
    assert!(!stock.has("BOLT-8", 121));
    assert!(!stock.has("NUT-8", 1));
    assert!(!stock.has("WASHER-8", 1));

    let want = Reservation {
        product: "BOLT-8".to_owned(),
        quantity: 100,
    };
    assert_eq!(stock.reserve("BOLT-8", 100), want);
    assert!(stock.has("BOLT-8", 20));
    assert!(!stock.has("BOLT-8", 21));

    fs::remove_dir_all(directory)?;
    Ok(())
}

#[test]
fn rejected_line_is_named_by_its_number() -> Result<(), Box<dyn Error>> {
    let directory = make_empty_directory("rejected_line_is_named_by_its_number")?;
    let path = directory.join("stock.txt");

    let malformed = [
        ("negative quantity", "NUT-8,40\nBOLT-8,-1\n"),
        ("quantity with a plus sign", "NUT-8,40\nBOLT-8,+5\n"),
    ];
    for (name, content) in malformed {
        fs::write(&path, content)?;
        let result = Stock::load(&path);
        assert!(
            matches!(result, Err(LoadError::Malformed { line: 2, .. })),
            "{name}: {result:?}"
        );
    }

    fs::write(&path, "BOLT-8,120\nBOLT-8,5\n")?;
    let result = Stock::load(&path);
    assert!(
        matches!(result, Err(LoadError::ListedTwice { line: 2, .. })),
        "{result:?}"
    );

    fs::remove_dir_all(directory)?;
    Ok(())
}

/// Returns the path of a new, empty directory for the test called `test_name`, replacing what an earlier run left.
fn make_empty_directory(test_name: &str) -> io::Result<PathBuf> {
    let directory = Path::new(env!("CARGO_TARGET_TMPDIR")).join(test_name);
    if directory.exists() {
        fs::remove_dir_all(&directory)?;
    }
    fs::create_dir_all(&directory)?;
    Ok(directory)
}
