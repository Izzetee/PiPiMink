//! Category detection (design D5 of router-decision-api).

use crate::snapshot::Snapshot;

/// One of the seven benchmark categories, or `general`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Category {
    CodingSecurity,
    Coding,
    Reasoning,
    Summarization,
    InstructionFollowing,
    CreativeWriting,
    FactualQa,
    General,
}

impl Category {
    /// The name the category has in the snapshot, the benchmarks and the decision reason.
    pub fn as_str(self) -> &'static str {
        match self {
            Self::CodingSecurity => "coding-security",
            Self::Coding => "coding",
            Self::Reasoning => "reasoning",
            Self::Summarization => "summarization",
            Self::InstructionFollowing => "instruction-following",
            Self::CreativeWriting => "creative-writing",
            Self::FactualQa => "factual-qa",
            Self::General => "general",
        }
    }
}

/// Maps the decision input to a category.
pub trait Classifier {
    fn classify(&self, input: &str) -> Category;
}

/// What `detect_category` found: an own category of the operator, or what the classifier says.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Detected<'a> {
    Own(OwnName<'a>),
    Classified(Category),
}

/// The name of an own category. Only a match against a snapshot makes one, so it is always a valid name.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct OwnName<'a>(&'a str);

impl<'a> Detected<'a> {
    pub fn as_str(self) -> &'a str {
        match self {
            Self::Own(OwnName(name)) => name,
            Self::Classified(category) => category.as_str(),
        }
    }
}

/// An own category wins from this many points.
const MIN_POINTS: usize = 2;
/// No folded term is longer: 64 characters of at most 4 bytes (design D14).
const MAX_TERM_BYTES: usize = 256;

/// The one way to a category: first the own categories of the snapshot, then the classifier (D5).
pub fn detect_category<'a>(
    input: &str,
    snapshot: &'a Snapshot,
    classifier: &dyn Classifier,
) -> Detected<'a> {
    match own_category(input, snapshot) {
        Some(name) => Detected::Own(OwnName(name)),
        None => Detected::Classified(classifier.classify(input)),
    }
}

/// The own category with the most points of its terms (benchmark-v2 D10). Only own categories have terms.
fn own_category<'a>(input: &str, snapshot: &'a Snapshot) -> Option<&'a str> {
    let categories = &snapshot.document().categories;
    if categories.values().all(|entry| entry.terms.is_none()) {
        return None;
    }
    let input = fold(input);
    let words = word_starts(&input);
    let (mut winner, mut most) = (None, MIN_POINTS - 1);
    // The names come in byte order and only more points replace the winner.
    for (name, entry) in categories {
        let points: usize = entry
            .terms
            .iter()
            .flatten()
            .filter(|term| {
                let folded = fold(term);
                starts_a_word(&words, folded.as_bytes())
            })
            .map(|term| if term.contains(' ') { 2 } else { 1 })
            .sum();
        if points > most {
            (winner, most) = (Some(name.as_str()), points);
        }
    }
    winner
}

/// The text from each beginning of a word on, cut to the length of the longest term, sorted.
fn word_starts(text: &str) -> Vec<&[u8]> {
    let mut inside = false;
    let mut words = Vec::new();
    for (at, c) in text.char_indices() {
        if !inside && let Some(rest) = text.as_bytes().get(at..) {
            words.push(rest.get(..MAX_TERM_BYTES).unwrap_or(rest));
        }
        inside = c.is_alphanumeric() || is_combining_mark(c);
    }
    words.sort_unstable();
    words
}

/// Whether a word begins with the term. In sorted order the first text not before the term has it, if any has.
fn starts_a_word(words: &[&[u8]], term: &[u8]) -> bool {
    let first = words.partition_point(|word| *word < term);
    words.get(first).is_some_and(|word| word.starts_with(term))
}

/// The marks of D5 that belong to the letter before them: the blocks of combining diacritical marks and the Cyrillic
/// ones.
fn is_combining_mark(c: char) -> bool {
    matches!(
        c,
        '\u{300}'..='\u{36f}'
            | '\u{483}'..='\u{489}'
            | '\u{1ab0}'..='\u{1aff}'
            | '\u{1dc0}'..='\u{1dff}'
            | '\u{20d0}'..='\u{20ff}'
            | '\u{fe20}'..='\u{fe2f}'
    )
}

/// Three backticks: counted once like a keyword of `coding`, but with this weight.
const CODE_FENCE: &str = "```";
const CODE_FENCE_WEIGHT: usize = 3;

/// The keywords of D5 in the priority order of their rows, English then German, written folded (see `fold`).
const KEYWORDS: [(Category, &[&str]); 7] = [
    (
        Category::CodingSecurity,
        &[
            "vulnerab",
            "exploit",
            "xss",
            "csrf",
            "injection",
            "cve-",
            "sanitiz",
            "owasp",
            "secure coding",
            "security review",
            "threat model",
            "schwachstelle",
            "sicherheitsluecke",
            "angriff",
            "einschleus",
            "absichern",
        ],
    ),
    (
        Category::Coding,
        &[
            "func ",
            "function",
            "class ",
            "def ",
            "import ",
            "compile",
            "stack trace",
            "traceback",
            "exception",
            "refactor",
            "unit test",
            "regex",
            "sql",
            "golang",
            "python",
            "javascript",
            "typescript",
            "java",
            "bug",
            "debug",
            "code",
            "funktion",
            "programmier",
            "fehlermeldung",
            "kompilier",
            "skript",
            "klasse ",
            "quelltext",
        ],
    ),
    (
        Category::Reasoning,
        &[
            "step by step",
            "prove that",
            "proof",
            "calculate",
            "solve",
            "logic",
            "puzzle",
            "math",
            "equation",
            "probability",
            "derive",
            "schritt fuer schritt",
            "beweise",
            "berechne",
            "loese ",
            "logik",
            "raetsel",
            "gleichung",
            "wahrscheinlichkeit",
            "herleit",
        ],
    ),
    (
        Category::Summarization,
        &[
            "summar",
            "tl;dr",
            "tldr",
            "key points",
            "condense",
            "shorten",
            "recap",
            "zusammenfass",
            "fasse ",
            "kernpunkte",
            "kuerze ",
        ],
    ),
    (
        Category::InstructionFollowing,
        &[
            "exactly",
            "format as",
            "in json",
            "as json",
            "bullet points",
            "no more than",
            "at most",
            "word limit",
            "only output",
            "respond with",
            "genau ",
            "formatiere",
            "als json",
            "stichpunkte",
            "hoechstens",
            "maximal",
            "antworte mit",
        ],
    ),
    (
        Category::CreativeWriting,
        &[
            "short story",
            "story about",
            "poem",
            "poetry",
            "lyrics",
            "fiction",
            "haiku",
            "slogan",
            "screenplay",
            "creative",
            "kurzgeschichte",
            "geschichte ueber",
            "gedicht",
            "liedtext",
            "maerchen",
            "werbespruch",
            "drehbuch",
            "kreativ",
        ],
    ),
    (
        Category::FactualQa,
        &[
            "what is",
            "what are",
            "who is",
            "who was",
            "when did",
            "when was",
            "where is",
            "how many",
            "capital of",
            "define ",
            "definition of",
            "was ist",
            "was sind",
            "wer ist",
            "wer war",
            "wann wurde",
            "wann war",
            "wo liegt",
            "wie viele",
            "hauptstadt",
            "definiere",
        ],
    ),
];

/// Lower-cases the text and writes `ä`, `ö`, `ü` and `ß` as `ae`, `oe`, `ue` and `ss`.
pub(crate) fn fold(text: &str) -> String {
    let mut folded = String::with_capacity(text.len());
    for c in text.chars().flat_map(char::to_lowercase) {
        match c {
            'ä' => folded.push_str("ae"),
            'ö' => folded.push_str("oe"),
            'ü' => folded.push_str("ue"),
            'ß' => folded.push_str("ss"),
            _ => folded.push(c),
        }
    }
    folded
}

/// The keyword classifier, variant (a) of D5.
#[derive(Clone, Copy, Debug, Default)]
pub struct KeywordClassifier;

impl Classifier for KeywordClassifier {
    fn classify(&self, input: &str) -> Category {
        let input = fold(input);
        let (mut winner, mut highest) = (Category::General, 0);
        for (category, keywords) in KEYWORDS {
            let mut count = keywords.iter().filter(|k| input.contains(**k)).count();
            if category == Category::Coding && input.contains(CODE_FENCE) {
                count += CODE_FENCE_WEIGHT;
            }
            // Only a higher count replaces the winner, so equal counts stay with the earlier row.
            if count > highest {
                (winner, highest) = (category, count);
            }
        }
        winner
    }
}
