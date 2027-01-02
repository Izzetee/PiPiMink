use std::fmt;

/// What is wrong with a document.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ErrorKind {
    TooLarge,
    Syntax,
    TrailingData,
    TooDeep,
    NumberOutOfRange,
    RepeatedKey,
    NotAnObject,
    MissingField,
    WrongType,
    UnsupportedSchema,
    InvalidTime,
    OutOfRange,
    TooFew,
    TooMany,
    TooShort,
    TooLong,
    InvalidName,
    InvalidValue,
    Duplicate,
    UnknownReference,
    UnnamedModel,
    TermsOnBuiltIn,
}

impl ErrorKind {
    fn text(self) -> &'static str {
        match self {
            Self::TooLarge => "document too large",
            Self::Syntax => "not JSON",
            Self::TrailingData => "data after the document",
            Self::TooDeep => "nested too deep",
            Self::NumberOutOfRange => "number out of range",
            Self::RepeatedKey => "repeated key",
            Self::NotAnObject => "not an object",
            Self::MissingField => "missing field",
            Self::WrongType => "wrong type",
            Self::UnsupportedSchema => "unsupported schema",
            Self::InvalidTime => "not an RFC 3339 time",
            Self::OutOfRange => "value out of range",
            Self::TooFew => "too few entries",
            Self::TooMany => "too many entries",
            Self::TooShort => "text too short",
            Self::TooLong => "text too long",
            Self::InvalidName => "invalid name",
            Self::InvalidValue => "invalid value",
            Self::Duplicate => "entry used twice",
            Self::UnknownReference => "unknown reference",
            Self::UnnamedModel => "model that no profile names",
            Self::TermsOnBuiltIn => "terms for a built-in category",
        }
    }
}

/// Where it is wrong: a position in the bytes, or a fixed text that names a field.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Place {
    Document,
    Position { line: usize, column: usize },
    Field(&'static str),
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct SnapshotError {
    pub kind: ErrorKind,
    pub place: Place,
}

impl SnapshotError {
    pub(super) fn new(kind: ErrorKind, place: Place) -> Self {
        Self { kind, place }
    }
}

impl fmt::Display for SnapshotError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self.place {
            Place::Document => write!(f, "{}", self.kind.text()),
            Place::Position { line, column } => {
                write!(f, "{} at line {line} column {column}", self.kind.text())
            }
            Place::Field(field) => write!(f, "{} at {field}", self.kind.text()),
        }
    }
}

impl std::error::Error for SnapshotError {}
