//! From bytes to a `Document`, in three linear passes and without a value tree beside the types:
//! the text as JSON (also the fields that are ignored later), then the schema number, then the types.

use std::borrow::Cow;
use std::collections::{BTreeMap, HashSet};
use std::fmt;
use std::marker::PhantomData;

use serde::de::value::MapAccessDeserializer;
use serde::de::{Deserialize, Deserializer, Error, MapAccess, SeqAccess, Visitor};

use super::{Document, ErrorKind, Place, SCHEMA, SnapshotError};

/// The longest document in bytes.
pub const MAX_DOCUMENT_BYTES: usize = 16 * 1024 * 1024;

/// How many objects and lists may be inside each other, the document included. It is the limit of `serde_json`.
pub const MAX_DEPTH: usize = 127;

const REPEATED_KEY: &str = "repeated key";
pub(super) const INVALID_TIME: &str = "invalid time";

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
        let Object(document) = read(text)?;
        Ok(document)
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

#[derive(serde::Deserialize)]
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

/// A map whose values are objects; none of them is read from a list.
pub(super) fn object_map<'de, D: Deserializer<'de>, V: Deserialize<'de>>(
    deserializer: D,
) -> Result<BTreeMap<String, V>, D::Error> {
    let map = BTreeMap::<String, Object<V>>::deserialize(deserializer)?;
    Ok(map.into_iter().map(|(k, Object(v))| (k, v)).collect())
}

/// For a field that may be `null` but not missing.
pub(super) fn present<'de, D: Deserializer<'de>, T: Deserialize<'de>>(
    deserializer: D,
) -> Result<Option<T>, D::Error> {
    Option::deserialize(deserializer)
}

/// For a field that may be missing but not `null`.
pub(super) fn present_option<'de, D: Deserializer<'de>, T: Deserialize<'de>>(
    deserializer: D,
) -> Result<Option<T>, D::Error> {
    T::deserialize(deserializer).map(Some)
}

/// Reads any value and keeps nothing: no object uses a key twice, no number overflows, the depth is limited.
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

    fn visit_str<E>(self, _: &str) -> Result<Self, E> {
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
        let mut keys = HashSet::new();
        while let Some(Key(key)) = map.next_key()? {
            if !keys.insert(key) {
                return Err(A::Error::custom(REPEATED_KEY));
            }
            map.next_value::<WellFormed>()?;
        }
        Ok(self)
    }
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

            fn visit_borrowed_str<E>(self, key: &'de str) -> Result<Self::Value, E> {
                Ok(Key(Cow::Borrowed(key)))
            }

            fn visit_str<E>(self, key: &str) -> Result<Self::Value, E> {
                Ok(Key(Cow::Owned(key.to_owned())))
            }
        }

        deserializer.deserialize_str(KeyVisitor)
    }
}
