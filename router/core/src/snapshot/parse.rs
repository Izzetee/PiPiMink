//! From bytes to a `Document`, in three linear passes and without a value tree beside the types:
//! the text as JSON (also the fields that are ignored later), then the schema number, then the types.

use std::borrow::Cow;
use std::collections::{BTreeMap, HashSet};
use std::fmt;
use std::hash::{BuildHasher, RandomState};
use std::marker::PhantomData;

use serde::Deserialize;
use serde::de::value::MapAccessDeserializer;
use serde::de::{Deserializer, Error, IgnoredAny, MapAccess, SeqAccess, Visitor};

use super::{
    BenchmarkResult, CategoryEntry, Document, ErrorKind, MAX_CATEGORIES, MAX_CLIENTS, MAX_MODELS,
    MAX_PROFILE_MODELS, MAX_PROFILES, MAX_TAG_CHARS, MAX_TAGS, MAX_TERMS, Model, Place, Profile,
    SCHEMA, SnapshotError, Timestamp,
};

/// The longest document in bytes.
pub const MAX_DOCUMENT_BYTES: usize = 16 * 1024 * 1024;

/// How many objects and lists may be inside each other, the document included. It is the limit of `serde_json`.
pub const MAX_DEPTH: usize = 127;

/// The most keys of any object, also of one that is ignored: as many as there may be models.
const MAX_KEYS: usize = MAX_MODELS;

/// The longest text in bytes after decoding, keys included. An error message of `serde_json` can copy a text of the
/// document, so no longer one gets past the first pass.
const MAX_TEXT_BYTES: usize = 1024;

const REPEATED_KEY: &str = "repeated key";
const INVALID_TIME: &str = "invalid time";
const TOO_MANY: &str = "too many entries";
const TOO_LONG: &str = "text too long";

impl Document {
    /// Reads the types. `validate` checks the rules of D14 on them.
    pub fn parse(bytes: &[u8]) -> Result<Self, SnapshotError> {
        let fail = |kind| SnapshotError::new(kind, Place::Document);
        if bytes.len() > MAX_DOCUMENT_BYTES {
            return Err(fail(ErrorKind::TooLarge));
        }
        let text = std::str::from_utf8(bytes).map_err(|_| fail(ErrorKind::Syntax))?;
        match text
            .trim_start_matches([' ', '\t', '\r', '\n'])
            .bytes()
            .next()
        {
            Some(b'{') => {}
            Some(b'[' | b'"' | b'-' | b'0'..=b'9' | b't' | b'f' | b'n') => {
                return Err(fail(ErrorKind::NotAnObject));
            }
            _ => return Err(fail(ErrorKind::Syntax)),
        }
        read::<WellFormed>(text)?;
        // Before the types: a later schema may change any of them.
        let Object(Header { schema }) = read(text)?;
        if schema != SCHEMA {
            return Err(fail(ErrorKind::UnsupportedSchema));
        }
        let Object(wire) = read::<Object<DocumentWire>>(text)?;
        Ok(Self {
            schema: wire.schema,
            default_profile: wire.default_profile,
            profiles: wire.profiles,
            clients: wire.clients,
            models: wire.models,
            categories: wire.categories,
        })
    }
}

fn read<'de, T: Deserialize<'de>>(text: &'de str) -> Result<T, SnapshotError> {
    let mut deserializer = serde_json::Deserializer::from_str(text);
    let value = T::deserialize(&mut deserializer).map_err(|e| convert(&e))?;
    deserializer.end().map_err(|e| convert(&e))?;
    Ok(value)
}

/// The message of `serde_json` can quote the document, so only its fixed beginning is looked at.
fn convert(error: &serde_json::Error) -> SnapshotError {
    let message = error.to_string();
    let kind = [
        ("missing field", ErrorKind::MissingField),
        ("duplicate field", ErrorKind::RepeatedKey),
        (REPEATED_KEY, ErrorKind::RepeatedKey),
        ("invalid type", ErrorKind::WrongType),
        ("invalid value", ErrorKind::OutOfRange),
        (INVALID_TIME, ErrorKind::InvalidTime),
        (TOO_MANY, ErrorKind::TooMany),
        (TOO_LONG, ErrorKind::TooLong),
        ("number out of range", ErrorKind::NumberOutOfRange),
        ("recursion limit exceeded", ErrorKind::TooDeep),
        ("trailing characters", ErrorKind::TrailingData),
    ]
    .into_iter()
    .find_map(|(start, kind)| message.starts_with(start).then_some(kind))
    .unwrap_or(ErrorKind::Syntax);
    let place = Place::Position {
        line: error.line(),
        column: error.column(),
    };
    SnapshotError::new(kind, place)
}

#[derive(Deserialize)]
struct Header {
    schema: u64,
}

/// A derived `Deserialize` also reads a struct from a list of its values; this one takes an object only.
struct Object<T>(T);

impl<'de, T: Deserialize<'de>> Deserialize<'de> for Object<T> {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        struct ObjectVisitor<T>(PhantomData<T>);

        impl<'de, T: Deserialize<'de>> Visitor<'de> for ObjectVisitor<T> {
            type Value = Object<T>;

            fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
                f.write_str("an object")
            }

            fn visit_map<A: MapAccess<'de>>(self, map: A) -> Result<Self::Value, A::Error> {
                T::deserialize(MapAccessDeserializer::new(map)).map(Object)
            }
        }

        deserializer.deserialize_map(ObjectVisitor(PhantomData))
    }
}

// The private twins of the public types. A value of the document reaches a public type only through them.

#[derive(Deserialize)]
struct DocumentWire {
    schema: u64,
    default_profile: String,
    #[serde(deserialize_with = "map::<_, Object<ProfileWire>, _, MAX_PROFILES>")]
    profiles: BTreeMap<String, Profile>,
    #[serde(deserialize_with = "map::<_, String, _, MAX_CLIENTS>")]
    clients: BTreeMap<String, String>,
    #[serde(deserialize_with = "map::<_, Object<ModelWire>, _, MAX_MODELS>")]
    models: BTreeMap<String, Model>,
    #[serde(deserialize_with = "map::<_, Object<CategoryWire>, _, MAX_CATEGORIES>")]
    categories: BTreeMap<String, CategoryEntry>,
}

#[derive(Deserialize)]
struct ProfileWire {
    #[serde(deserialize_with = "list::<_, MAX_PROFILE_MODELS>")]
    models: Vec<String>,
    default_model: String,
    reasoning_effort: String,
}

#[derive(Deserialize)]
struct ModelWire {
    #[serde(deserialize_with = "tags")]
    strengths: Box<str>,
    #[serde(deserialize_with = "tags")]
    weaknesses: Box<str>,
    #[serde(deserialize_with = "map::<_, Object<ResultWire>, _, MAX_CATEGORIES>")]
    benchmarks: BTreeMap<String, BenchmarkResult>,
}

#[derive(Deserialize)]
struct ResultWire {
    score: f64,
    margin: f64,
    results: u64,
    // `null`, but not missing.
    #[serde(deserialize_with = "Option::deserialize")]
    latency_ms: Option<u32>,
    #[serde(deserialize_with = "time")]
    last_run_at: Timestamp,
}

#[derive(Deserialize)]
struct CategoryWire {
    #[serde(default, deserialize_with = "terms")]
    terms: Option<Vec<String>>,
}

impl From<Object<ProfileWire>> for Profile {
    fn from(Object(wire): Object<ProfileWire>) -> Self {
        Self {
            models: wire.models,
            default_model: wire.default_model,
            reasoning_effort: wire.reasoning_effort,
        }
    }
}

impl From<Object<ModelWire>> for Model {
    fn from(Object(wire): Object<ModelWire>) -> Self {
        Self {
            strengths: wire.strengths,
            weaknesses: wire.weaknesses,
            // The map gives the order of the names and the exact length.
            benchmarks: wire
                .benchmarks
                .into_iter()
                .map(|(category, result)| (category.into_boxed_str(), result))
                .collect(),
        }
    }
}

impl From<Object<ResultWire>> for BenchmarkResult {
    fn from(Object(wire): Object<ResultWire>) -> Self {
        Self {
            score: wire.score,
            margin: wire.margin,
            results: wire.results,
            latency_ms: wire.latency_ms,
            last_run_at: wire.last_run_at,
        }
    }
}

impl From<Object<CategoryWire>> for CategoryEntry {
    fn from(Object(wire): Object<CategoryWire>) -> Self {
        Self { terms: wire.terms }
    }
}

/// A map of at most `MAX` entries; the entry after them is not read.
fn map<'de, D, V, T, const MAX: usize>(deserializer: D) -> Result<BTreeMap<String, T>, D::Error>
where
    D: Deserializer<'de>,
    V: Deserialize<'de> + Into<T>,
{
    struct Entries<V, T, const MAX: usize>(PhantomData<(V, T)>);

    impl<'de, V: Deserialize<'de> + Into<T>, T, const MAX: usize> Visitor<'de> for Entries<V, T, MAX> {
        type Value = BTreeMap<String, T>;

        fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
            f.write_str("an object")
        }

        fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Self::Value, A::Error> {
            let mut entries = BTreeMap::new();
            while let Some(key) = map.next_key::<String>()? {
                if entries.len() == MAX {
                    return Err(A::Error::custom(TOO_MANY));
                }
                entries.insert(key, map.next_value::<V>()?.into());
            }
            Ok(entries)
        }
    }

    deserializer.deserialize_map(Entries::<V, T, MAX>(PhantomData))
}

/// A list of at most `MAX` strings.
fn list<'de, D: Deserializer<'de>, const MAX: usize>(
    deserializer: D,
) -> Result<Vec<String>, D::Error> {
    let mut list = Vec::new();
    deserializer.deserialize_seq(Strings::<_, MAX>(|text: String| {
        list.push(text);
        Ok(())
    }))?;
    Ok(list)
}

fn terms<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Option<Vec<String>>, D::Error> {
    list::<_, MAX_TERMS>(deserializer).map(Some)
}

fn tags<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Box<str>, D::Error> {
    let mut joined = String::new();
    let mut first = true;
    deserializer.deserialize_seq(Strings::<_, MAX_TAGS>(|tag: String| {
        if tag.chars().count() > MAX_TAG_CHARS {
            return Err(TOO_LONG);
        }
        if !first {
            joined.push('\n');
        }
        first = false;
        // Character by character, as `fold` does: `str::to_lowercase` treats a final sigma differently.
        joined.extend(tag.chars().flat_map(char::to_lowercase));
        Ok(())
    }))?;
    Ok(joined.into_boxed_str())
}

/// Hands each string of a list of at most `MAX` to the function; the entry after them is not looked at.
struct Strings<F, const MAX: usize>(F);

impl<'de, F: FnMut(String) -> Result<(), &'static str>, const MAX: usize> Visitor<'de>
    for Strings<F, MAX>
{
    type Value = ();

    fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("a list")
    }

    fn visit_seq<A: SeqAccess<'de>>(mut self, mut seq: A) -> Result<(), A::Error> {
        for _ in 0..MAX {
            let Some(text) = seq.next_element()? else {
                return Ok(());
            };
            (self.0)(text).map_err(A::Error::custom)?;
        }
        match seq.next_element::<IgnoredAny>()? {
            Some(_) => Err(A::Error::custom(TOO_MANY)),
            None => Ok(()),
        }
    }
}

fn time<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Timestamp, D::Error> {
    let text = String::deserialize(deserializer)?;
    Timestamp::parse(&text).ok_or_else(|| D::Error::custom(INVALID_TIME))
}

/// Reads any value and keeps nothing: no object uses a key twice, no number overflows, depth and texts are limited.
struct WellFormed;

impl<'de> Deserialize<'de> for WellFormed {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        deserializer.deserialize_any(WellFormed)
    }
}

impl<'de> Visitor<'de> for WellFormed {
    type Value = WellFormed;

    fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("a JSON value")
    }

    fn visit_bool<E>(self, _: bool) -> Result<Self, E> {
        Ok(self)
    }

    fn visit_i64<E>(self, _: i64) -> Result<Self, E> {
        Ok(self)
    }

    fn visit_u64<E>(self, _: u64) -> Result<Self, E> {
        Ok(self)
    }

    fn visit_f64<E>(self, _: f64) -> Result<Self, E> {
        Ok(self)
    }

    fn visit_str<E: Error>(self, text: &str) -> Result<Self, E> {
        check_text(text)?;
        Ok(self)
    }

    fn visit_unit<E>(self) -> Result<Self, E> {
        Ok(self)
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Self, A::Error> {
        while seq.next_element::<WellFormed>()?.is_some() {}
        Ok(self)
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Self, A::Error> {
        // A hash of each key, not the key: the sets of all enclosing objects are held at once. Equal keys always
        // have equal hashes; two different ones collide about never, and the seed is random.
        let mut keys = HashSet::new();
        let hasher = RandomState::new();
        while let Some(Key(key)) = map.next_key()? {
            if keys.len() == MAX_KEYS {
                return Err(A::Error::custom(TOO_MANY));
            }
            if !keys.insert(hasher.hash_one(&key)) {
                return Err(A::Error::custom(REPEATED_KEY));
            }
            map.next_value::<WellFormed>()?;
        }
        Ok(self)
    }
}

fn check_text<E: Error>(text: &str) -> Result<(), E> {
    if text.len() > MAX_TEXT_BYTES {
        return Err(E::custom(TOO_LONG));
    }
    Ok(())
}

/// An object key, borrowed from the document unless it holds an escape.
struct Key<'a>(Cow<'a, str>);

impl<'de> Deserialize<'de> for Key<'de> {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        struct KeyVisitor;

        impl<'de> Visitor<'de> for KeyVisitor {
            type Value = Key<'de>;

            fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
                f.write_str("a key")
            }

            fn visit_borrowed_str<E: Error>(self, key: &'de str) -> Result<Self::Value, E> {
                check_text(key)?;
                Ok(Key(Cow::Borrowed(key)))
            }

            // The length is checked before the key is copied.
            fn visit_str<E: Error>(self, key: &str) -> Result<Self::Value, E> {
                check_text(key)?;
                Ok(Key(Cow::Owned(key.to_owned())))
            }
        }

        deserializer.deserialize_str(KeyVisitor)
    }
}
