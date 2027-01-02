//! The rules of design D14, with the limits of D3 that apply to the document. A step of its own on the types.

use std::collections::{BTreeMap, BTreeSet};

use super::{
    CategoryEntry, Document, ErrorKind, MAX_CATEGORIES, MAX_CLIENTS, MAX_MODELS,
    MAX_OWN_CATEGORIES, MAX_PROFILE_MODELS, MAX_PROFILES, MAX_TERMS, Model, Place, Profile, SCHEMA,
    Snapshot, SnapshotError,
};
use crate::classify::{Category, fold};

const MAX_CLIENT_CHARS: usize = 128;
const MIN_TERM_CHARS: usize = 3;
const MAX_TERM_CHARS: usize = 64;
const MAX_RESULTS: u64 = 1_000_000;
const REASONING_EFFORTS: [&str; 5] = ["", "minimal", "low", "medium", "high"];
const BUILT_IN: [Category; 7] = [
    Category::CodingSecurity,
    Category::Coding,
    Category::Reasoning,
    Category::Summarization,
    Category::InstructionFollowing,
    Category::CreativeWriting,
    Category::FactualQa,
];

type Checked = Result<(), SnapshotError>;

fn require(holds: bool, kind: ErrorKind, field: &'static str) -> Checked {
    if holds {
        Ok(())
    } else {
        Err(SnapshotError::new(kind, Place::Field(field)))
    }
}

impl Document {
    /// Checks every rule; a document that breaks one is rejected as a whole.
    pub fn validate(mut self) -> Result<Snapshot, SnapshotError> {
        require(
            self.schema == SCHEMA,
            ErrorKind::UnsupportedSchema,
            "schema",
        )?;
        // The counts first, so that nothing is built from an oversized map.
        require(!self.profiles.is_empty(), ErrorKind::TooFew, "profiles")?;
        require(
            self.profiles.len() <= MAX_PROFILES,
            ErrorKind::TooMany,
            "profiles",
        )?;
        require(
            self.clients.len() <= MAX_CLIENTS,
            ErrorKind::TooMany,
            "clients",
        )?;
        require(
            self.models.len() <= MAX_MODELS,
            ErrorKind::TooMany,
            "models",
        )?;
        categories(&self.categories)?;
        let named = profiles(&self.profiles)?;
        for (client, profile) in &self.clients {
            let field = "clients (a name)";
            require(!client.is_empty(), ErrorKind::InvalidName, field)?;
            require(
                client.chars().count() <= MAX_CLIENT_CHARS,
                ErrorKind::TooLong,
                field,
            )?;
            require(
                !client.chars().any(char::is_control),
                ErrorKind::InvalidName,
                field,
            )?;
            require(
                self.profiles.contains_key(profile),
                ErrorKind::UnknownReference,
                "clients[]",
            )?;
        }
        require(
            self.default_profile.is_empty() || self.profiles.contains_key(&self.default_profile),
            ErrorKind::UnknownReference,
            "default_profile",
        )?;
        for (name, model) in &self.models {
            // A named model also has a valid name.
            require(
                named.contains(name.as_str()),
                ErrorKind::UnnamedModel,
                "models (a name)",
            )?;
            evidence(model, &self.categories)?;
        }
        // Adding zero turns `-0.0` into `0.0` and changes no other value.
        for model in self.models.values_mut() {
            for result in model.benchmarks.values_mut() {
                result.score += 0.0;
                result.margin += 0.0;
            }
        }
        Ok(Snapshot(self))
    }
}

fn categories(categories: &BTreeMap<String, CategoryEntry>) -> Checked {
    require(
        categories.len() <= MAX_CATEGORIES,
        ErrorKind::TooMany,
        "categories",
    )?;
    let mut own = 0;
    for (name, entry) in categories {
        require(
            is_name(name, 40) && name != Category::General.as_str(),
            ErrorKind::InvalidName,
            "categories (a name)",
        )?;
        let built_in = BUILT_IN.iter().any(|c| c.as_str() == name);
        own += usize::from(!built_in);
        let field = "categories[].terms";
        let Some(terms) = &entry.terms else { continue };
        require(!built_in, ErrorKind::TermsOnBuiltIn, field)?;
        require(terms.len() <= MAX_TERMS, ErrorKind::TooMany, field)?;
        let mut seen = BTreeSet::new();
        for term in terms {
            require(
                !term.chars().any(char::is_control),
                ErrorKind::InvalidValue,
                field,
            )?;
            // Judged as the matching sees it (benchmark-v2 D10).
            let folded = fold(term);
            let length = folded.chars().count();
            require(length >= MIN_TERM_CHARS, ErrorKind::TooShort, field)?;
            require(length <= MAX_TERM_CHARS, ErrorKind::TooLong, field)?;
            require(
                folded.starts_with(char::is_alphanumeric) && !folded.ends_with(char::is_whitespace),
                ErrorKind::InvalidValue,
                field,
            )?;
            require(seen.insert(folded), ErrorKind::Duplicate, field)?;
        }
    }
    require(own <= MAX_OWN_CATEGORIES, ErrorKind::TooMany, "categories")
}

/// Checks the profiles and returns every model they name.
fn profiles(profiles: &BTreeMap<String, Profile>) -> Result<BTreeSet<&str>, SnapshotError> {
    let mut named = BTreeSet::new();
    for (name, profile) in profiles {
        require(
            is_name(name, 64),
            ErrorKind::InvalidName,
            "profiles (a name)",
        )?;
        let field = "profiles[].models";
        require(!profile.models.is_empty(), ErrorKind::TooFew, field)?;
        require(
            profile.models.len() <= MAX_PROFILE_MODELS,
            ErrorKind::TooMany,
            field,
        )?;
        let mut models = BTreeSet::new();
        for model in &profile.models {
            require(
                is_model_name(model) && !profiles.contains_key(model),
                ErrorKind::InvalidName,
                field,
            )?;
            require(models.insert(model.as_str()), ErrorKind::Duplicate, field)?;
        }
        require(
            models.contains(profile.default_model.as_str()),
            ErrorKind::UnknownReference,
            "profiles[].default_model",
        )?;
        require(
            REASONING_EFFORTS.contains(&profile.reasoning_effort.as_str()),
            ErrorKind::InvalidValue,
            "profiles[].reasoning_effort",
        )?;
        named.append(&mut models);
    }
    Ok(named)
}

fn evidence(model: &Model, categories: &BTreeMap<String, CategoryEntry>) -> Checked {
    for (category, result) in &model.benchmarks {
        require(
            categories.contains_key(category),
            ErrorKind::UnknownReference,
            "models[].benchmarks (a category)",
        )?;
        // `contains` is false for NaN and the infinities.
        require(
            (0.0..=1.0).contains(&result.score),
            ErrorKind::OutOfRange,
            "models[].benchmarks[].score",
        )?;
        require(
            (0.0..=1.0).contains(&result.margin),
            ErrorKind::OutOfRange,
            "models[].benchmarks[].margin",
        )?;
        require(
            result.results <= MAX_RESULTS,
            ErrorKind::OutOfRange,
            "models[].benchmarks[].results",
        )?;
        require(
            result.latency_ms != Some(0),
            ErrorKind::OutOfRange,
            "models[].benchmarks[].latency_ms",
        )?;
    }
    Ok(())
}

/// `^[a-z0-9][a-z0-9_-]*$` with at most `max` bytes.
fn is_name(name: &str, max: usize) -> bool {
    let first = |c: u8| c.is_ascii_lowercase() || c.is_ascii_digit();
    name.len() <= max
        && name.bytes().next().is_some_and(first)
        && name.bytes().all(|c| first(c) || b"_-".contains(&c))
}

/// `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,199}$`, the model name pattern of D3.
fn is_model_name(name: &str) -> bool {
    name.len() <= 200
        && name
            .bytes()
            .next()
            .is_some_and(|c| c.is_ascii_alphanumeric())
        && name
            .bytes()
            .all(|c| c.is_ascii_alphanumeric() || b"._:/@+-".contains(&c))
}
