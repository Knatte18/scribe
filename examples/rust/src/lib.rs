//! Keeps track of how much of each product a warehouse has in stock.
//! It loads the stock from a text file, answers whether a quantity is left, and reserves products.

use std::collections::HashMap;
use std::error::Error;
use std::fmt;
use std::fs;
use std::io;
use std::path::Path;

/// The quantity left of each product, by product code.
#[derive(Debug)]
pub struct Stock {
    quantities: HashMap<String, u32>,
}

/// A quantity of one product that has been taken out of the stock.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Reservation {
    pub product: String,
    pub quantity: u32,
}

/// The reason a stock file could not be loaded.
/// Lines are numbered from one.
#[derive(Debug)]
pub enum LoadError {
    Unreadable(io::Error),
    Malformed { line: usize, text: String },
    ListedTwice { line: usize, product: String },
}

impl Stock {
    /// Returns the stock listed in the text file at `path`.
    /// Each line holds one item, a product code and a whole quantity separated by a comma, such as `BOLT-8,120`,
    /// and no product is listed twice.
    pub fn load(path: &Path) -> Result<Self, LoadError> {
        let content = fs::read_to_string(path).map_err(LoadError::Unreadable)?;

        let mut quantities = HashMap::new();
        for (line, text) in (1..).zip(content.lines()) {
            let Some((product, quantity)) = parse_item(text) else {
                let text = text.to_owned();
                return Err(LoadError::Malformed { line, text });
            };
            if quantities.insert(product.to_owned(), quantity).is_some() {
                let product = product.to_owned();
                return Err(LoadError::ListedTwice { line, product });
            }
        }

        log::info!(
            "Loaded {} products from {}",
            quantities.len(),
            path.display()
        );
        Ok(Self { quantities })
    }

    /// Reports whether at least `quantity` of `product` is in stock.
    /// A product that was never listed counts as sold out.
    pub fn has(&self, product: &str, quantity: u32) -> bool {
        self.quantities.get(product).copied().unwrap_or(0) >= quantity
    }

    /// Takes `quantity` of `product` out of the stock and returns the reservation.
    /// The stock must hold at least that quantity.
    pub fn reserve(&mut self, product: &str, quantity: u32) -> Reservation {
        let product = product.to_owned();
        *self.quantities.entry(product.clone()).or_default() -= quantity;
        Reservation { product, quantity }
    }
}

impl fmt::Display for LoadError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Unreadable(_) => write!(f, "cannot read the stock file"),
            Self::Malformed { line, text } => write!(
                f,
                "line {line}: expected a product code and a whole quantity separated by a comma, got {text:?}"
            ),
            Self::ListedTwice { line, product } => {
                write!(f, "line {line}: product {product} is already listed")
            }
        }
    }
}

impl Error for LoadError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::Unreadable(error) => Some(error),
            Self::Malformed { .. } | Self::ListedTwice { .. } => None,
        }
    }
}

/// Returns the product code and the quantity that a line such as `BOLT-8,120` holds, or `None` for any other line.
fn parse_item(line: &str) -> Option<(&str, u32)> {
    let (product, quantity) = line.split_once(',')?;
    // Parsing to an integer alone would accept a leading plus sign.
    if product.is_empty() || !quantity.bytes().all(|byte| byte.is_ascii_digit()) {
        return None;
    }
    Some((product, quantity.parse().ok()?))
}
