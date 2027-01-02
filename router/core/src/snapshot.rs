//! The snapshot that Management hands to the router (design D14 of router-decision-api): types, parsing and
//! validation. Names and tags in it are untrusted, so no error and no `Debug` output holds a value of the document.

mod error;
mod parse;
mod time;
mod validate;

use std::collections::BTreeMap;
use std::fmt;

use serde::Deserialize;

pub use error::{ErrorKind, Place, SnapshotError};
pub use parse::{MAX_DEPTH, MAX_DOCUMENT_BYTES};
pub use time::Timestamp;

use parse::{object_map, present, present_option};

/// The schema this router reads. It is the first one, so there is no previous version yet.
pub const SCHEMA: u64 = 1;

/// A parsed document that is not validated yet.
#[derive(Deserialize)]
pub struct Document {
    pub schema: u64,
    pub default_profile: String,
    #[serde(deserialize_with = "object_map")]
    pub profiles: BTreeMap<String, Profile>,
    /// Client name to profile name.
    pub clients: BTreeMap<String, String>,
    /// The available models.
    #[serde(deserialize_with = "object_map")]
    pub models: BTreeMap<String, Model>,
    /// The active categories.
    #[serde(deserialize_with = "object_map")]
    pub categories: BTreeMap<String, CategoryEntry>,
}

#[derive(Deserialize)]
pub struct Profile {
    pub models: Vec<String>,
    pub default_model: String,
    pub reasoning_effort: String,
}

#[derive(Deserialize)]
pub struct Model {
    pub strengths: Vec<String>,
    pub weaknesses: Vec<String>,
    /// Category name to the evidence for it.
    #[serde(deserialize_with = "object_map")]
    pub benchmarks: BTreeMap<String, BenchmarkResult>,
}

#[derive(Deserialize)]
pub struct BenchmarkResult {
    pub score: f64,
    pub margin: f64,
    /// The number of distinct tasks.
    pub results: u64,
    #[serde(deserialize_with = "present")]
    pub latency_ms: Option<u32>,
    pub last_run_at: Timestamp,
}

#[derive(Deserialize)]
pub struct CategoryEntry {
    /// The words the operator confirmed for an own category.
    #[serde(default, deserialize_with = "present_option")]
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
