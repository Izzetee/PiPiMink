//! Category detection (design D5 of router-decision-api).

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
