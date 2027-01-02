//! The snapshot that Management hands to the router (design D14 of router-decision-api): types, parsing and
//! validation. Names and tags in it are untrusted, so no error and no `Debug` output holds a value of the document.

mod error;
mod parse;
mod time;
mod validate;

use std::collections::BTreeMap;
use std::fmt;

pub use error::{ErrorKind, Place, SnapshotError};
pub use parse::{MAX_DEPTH, MAX_DOCUMENT_BYTES};
pub use time::Timestamp;

/// The schema this router reads. It is the first one, so there is no previous version yet.
pub const SCHEMA: u64 = 1;

// D14 "Validation" with the limits of D3. Reading stops at the limits of entries.
const MAX_PROFILES: usize = 100;
const MAX_PROFILE_MODELS: usize = 200;
const MAX_CLIENTS: usize = 10_000;
const MAX_MODELS: usize = 20_000;
/// The seven built-in categories and `MAX_OWN_CATEGORIES`; also the results of one model.
const MAX_CATEGORIES: usize = 57;
const MAX_OWN_CATEGORIES: usize = 50;
const MAX_TERMS: usize = 40;
const MAX_TAGS: usize = 64;
const MAX_TAG_CHARS: usize = 64;

// None of these types implements `Deserialize`: `parse` reads them through private twins, so that no code outside
// this module gets one from outside data without the limits.

/// A parsed document that is not validated yet.
pub struct Document {
    pub schema: u64,
    pub default_profile: String,
    pub profiles: BTreeMap<String, Profile>,
    /// Client name to profile name.
    pub clients: BTreeMap<String, String>,
    /// The available models.
    pub models: BTreeMap<String, Model>,
    /// The active categories.
    pub categories: BTreeMap<String, CategoryEntry>,
}

pub struct Profile {
    pub models: Vec<String>,
    pub default_model: String,
    pub reasoning_effort: String,
}

pub struct Model {
    /// The tags in lower case with a line feed between them: one text takes much less memory than many.
    strengths: Box<str>,
    weaknesses: Box<str>,
    /// Category name and the evidence for it, sorted by name. A map of its own per model would take much more memory.
    benchmarks: Box<[(Box<str>, BenchmarkResult)]>,
}

impl Model {
    /// The evidence for a category.
    pub fn benchmark(&self, category: &str) -> Option<&BenchmarkResult> {
        let index = self.position(category)?;
        self.benchmarks.get(index).map(|(_, result)| result)
    }

    /// The same, to change a document before it is validated.
    pub fn benchmark_mut(&mut self, category: &str) -> Option<&mut BenchmarkResult> {
        let index = self.position(category)?;
        self.benchmarks.get_mut(index).map(|(_, result)| result)
    }

    /// The categories with evidence and the evidence, in name order.
    pub fn benchmarks(&self) -> impl Iterator<Item = (&str, &BenchmarkResult)> {
        self.benchmarks
            .iter()
            .map(|(category, result)| (&**category, result))
    }

    fn position(&self, category: &str) -> Option<usize> {
        self.benchmarks
            .binary_search_by(|(name, _)| (**name).cmp(category))
            .ok()
    }

    /// Whether one of the strengths contains the term, which is given in lower case.
    pub fn strength_contains(&self, term: &str) -> bool {
        tag_contains(&self.strengths, term)
    }

    /// Whether one of the weaknesses contains the term, which is given in lower case.
    pub fn weakness_contains(&self, term: &str) -> bool {
        tag_contains(&self.weaknesses, term)
    }
}

/// A term with a line feed would reach across two tags.
fn tag_contains(tags: &str, term: &str) -> bool {
    !term.is_empty() && !term.contains('\n') && tags.contains(term)
}

pub struct BenchmarkResult {
    pub score: f64,
    pub margin: f64,
    /// The number of distinct tasks.
    pub results: u64,
    pub latency_ms: Option<u32>,
    pub last_run_at: Timestamp,
}

pub struct CategoryEntry {
    /// The words the operator confirmed for an own category.
    pub terms: Option<Vec<String>>,
}

/// A validated document. It cannot be changed.
pub struct Snapshot(Document);

impl Snapshot {
    /// The one way from bytes, of the network or the disk, to a snapshot. An invalid one is rejected as a whole.
    pub fn from_bytes(bytes: &[u8]) -> Result<Self, SnapshotError> {
        Document::parse(bytes)?.validate()
    }

    pub fn document(&self) -> &Document {
        &self.0
    }
}

impl fmt::Debug for Snapshot {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let d = &self.0;
        write!(
            f,
            "Snapshot(schema {}, {} profiles, {} clients, {} models, {} categories)",
            d.schema,
            d.profiles.len(),
            d.clients.len(),
            d.models.len(),
            d.categories.len()
        )
    }
}
