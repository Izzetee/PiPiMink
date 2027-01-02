//! The keyword classifier and the own categories of design D5 of router-decision-api.
#![allow(clippy::panic, reason = "test helper")]

use pipimink_router_core::classify::{
    Category, Classifier, Detected, KeywordClassifier, detect_category,
};
use pipimink_router_core::snapshot::Snapshot;

use Category::{
    Coding, CodingSecurity, CreativeWriting, FactualQa, General, InstructionFollowing, Reasoning,
    Summarization,
};

fn classify(input: &str) -> Category {
    KeywordClassifier.classify(input)
}

fn assert_all(cases: &[(&str, Category)]) {
    for (input, category) in cases {
        assert_eq!(classify(input), *category, "{input:?}");
    }
}

#[test]
fn table_of_d5() {
    assert_all(&[
        (
            "Refactor this Go function:\n```go\nfunc a() {}\n```",
            Coding,
        ),
        (
            "Is this login form vulnerable to XSS or SQL injection?",
            CodingSecurity,
        ),
        (
            "Solve step by step: what is the probability of two sixes?",
            Reasoning,
        ),
        ("Summarize this article in three key points", Summarization),
        (
            "Respond with exactly three bullet points in JSON",
            InstructionFollowing,
        ),
        ("Write a haiku about autumn", CreativeWriting),
        ("What is the capital of Australia?", FactualQa),
        ("Debug this short story generator", Coding),
        ("Tell me a short story about a bug", CreativeWriting),
        (
            "Schreibe eine Python-Funktion, die eine Liste sortiert",
            Coding,
        ),
        (
            "Hat dieses Login-Formular eine Sicherheitslücke oder Schwachstelle?",
            CodingSecurity,
        ),
        (
            "Berechne Schritt für Schritt die Wahrscheinlichkeit für zwei Sechser",
            Reasoning,
        ),
        ("Loese diese Gleichung", Reasoning),
        ("Fasse den Text in drei Kernpunkten zusammen", Summarization),
        (
            "Antworte mit höchstens drei Stichpunkten als JSON",
            InstructionFollowing,
        ),
        ("Schreibe ein Gedicht über den Herbst", CreativeWriting),
        ("Was ist die Hauptstadt von Australien?", FactualQa),
        ("Hello there", General),
        ("Guten Morgen", General),
        ("", General),
    ]);
}

/// Every keyword of the D5 table, written as the design writes it, alone yields its category.
#[test]
fn every_keyword_of_d5() {
    let table: [(Category, &[&str]); 7] = [
        (
            CodingSecurity,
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
                "sicherheitslücke",
                "angriff",
                "einschleus",
                "absichern",
            ],
        ),
        (
            Coding,
            &[
                "```",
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
            Reasoning,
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
                "schritt für schritt",
                "beweise",
                "berechne",
                "löse ",
                "logik",
                "rätsel",
                "gleichung",
                "wahrscheinlichkeit",
                "herleit",
            ],
        ),
        (
            Summarization,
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
                "kürze ",
            ],
        ),
        (
            InstructionFollowing,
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
                "höchstens",
                "maximal",
                "antworte mit",
            ],
        ),
        (
            CreativeWriting,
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
                "geschichte über",
                "gedicht",
                "liedtext",
                "märchen",
                "werbespruch",
                "drehbuch",
                "kreativ",
            ],
        ),
        (
            FactualQa,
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
    for (category, keywords) in table {
        for keyword in keywords {
            assert_eq!(classify(keyword), category, "{keyword:?}");
        }
    }
}

#[test]
fn case_and_umlauts_are_folded() {
    assert_all(&[
        ("SICHERHEITSLÜCKE", CodingSecurity),
        ("Sicherheitsluecke", CodingSecurity),
        ("SCHRITT FÜR SCHRITT", Reasoning),
        ("schritt fuer schritt", Reasoning),
        ("Löse das", Reasoning),
        ("LOESE das", Reasoning),
        ("ein Rätsel", Reasoning),
        ("ein RAETSEL", Reasoning),
        ("Kürze das", Summarization),
        ("kuerze das", Summarization),
        ("HÖCHSTENS", InstructionFollowing),
        ("hoechstens", InstructionFollowing),
        ("eine Geschichte über uns", CreativeWriting),
        ("eine geschichte ueber uns", CreativeWriting),
        ("Märchen", CreativeWriting),
        ("MAERCHEN", CreativeWriting),
        ("PYTHON", Coding),
    ]);
}

#[test]
fn the_code_fence_weighs_three() {
    assert_all(&[
        // 3 against 2 of a later row.
        ("``` haiku poem", Coding),
        // 3 against 3 of an earlier row: the earlier row wins.
        ("``` xss csrf owasp", CodingSecurity),
        // 3 against 2 of an earlier row.
        ("``` xss csrf", Coding),
        // A second fence adds nothing: 3 against 4.
        ("``` ``` haiku poem lyrics slogan", CreativeWriting),
    ]);
}

#[test]
fn each_keyword_counts_once() {
    assert_all(&[
        ("bug bug bug haiku poem", CreativeWriting),
        ("haiku haiku haiku bug debug", Coding),
    ]);
}

#[test]
fn equal_counts_go_to_the_earlier_row() {
    assert_all(&[
        ("xss python", CodingSecurity),
        ("python proof", Coding),
        ("proof recap", Reasoning),
        ("recap exactly", Summarization),
        ("exactly haiku", InstructionFollowing),
        ("haiku who is", CreativeWriting),
    ]);
}

#[test]
fn quoted_keywords_need_their_space() {
    for (with, category) in [
        ("func ", Coding),
        ("class ", Coding),
        ("def ", Coding),
        ("import ", Coding),
        ("klasse ", Coding),
        ("löse ", Reasoning),
        ("fasse ", Summarization),
        ("kürze ", Summarization),
        ("genau ", InstructionFollowing),
        ("define ", FactualQa),
    ] {
        let word = with.trim_end();
        assert_eq!(classify(with), category, "{with:?}");
        for without in [word.to_string(), format!("{word}\n"), format!("{word}.")] {
            assert_eq!(classify(&without), General, "{without:?}");
        }
    }
}

#[test]
fn no_hit_is_general() {
    assert_all(&[("   \n\t", General), ("İstanbul ẞ 🦀 \u{0}", General)]);
}

#[test]
fn category_names() {
    let names = [
        CodingSecurity,
        Coding,
        Reasoning,
        Summarization,
        InstructionFollowing,
        CreativeWriting,
        FactualQa,
        General,
    ]
    .map(Category::as_str);
    assert_eq!(
        names,
        [
            "coding-security",
            "coding",
            "reasoning",
            "summarization",
            "instruction-following",
            "creative-writing",
            "factual-qa",
            "general",
        ]
    );
}

#[test]
fn sharp_s_is_folded() {
    assert_all(&[
        ("Faße das", Summarization),
        ("ZUSAMMENFAẞUNG", Summarization),
    ]);
}

/// A classifier with a fixed answer that no own category of these tests has as its name.
struct Fixed;

impl Classifier for Fixed {
    fn classify(&self, _: &str) -> Category {
        FactualQa
    }
}

/// A snapshot whose categories are `coding` and these.
fn snapshot(categories: &str) -> Snapshot {
    let document = format!(
        r#"{{"schema":1,"default_profile":"","profiles":{{"p":{{"models":["m"],"default_model":"m","reasoning_effort":""}}}},"clients":{{}},"models":{{}},"categories":{{"coding":{{}},{categories}}}}}"#
    );
    match Snapshot::from_bytes(document.as_bytes()) {
        Ok(snapshot) => snapshot,
        Err(error) => panic!("test snapshot: {:?}", error.kind),
    }
}

fn assert_detected(snapshot: &Snapshot, cases: &[(&str, &str)]) {
    for (input, category) in cases {
        let detected = detect_category(input, snapshot, &Fixed);
        assert_eq!(detected.as_str(), *category, "{input:?}");
        // An own name never stands for what the classifier said, and the other way round.
        assert_eq!(
            matches!(detected, Detected::Classified(_)),
            *category == "factual-qa",
            "{input:?}"
        );
    }
}

const TAX: &str = r#""tax-letters":{"terms":["steuer","einspruch","tax return"]}"#;

/// The six rows of the table of benchmark-v2 D10: the categories, the input and the result.
fn d10_rows() -> [(String, &'static str, &'static str); 6] {
    let law = format!(r#"{TAX},"law":{{"terms":["einspruch","steuer"]}}"#);
    let rent = r#""rent":{"terms":["muenchen","wohnung"]}"#;
    [
        (
            TAX.into(),
            "Einspruch gegen die Steuererklärung",
            "tax-letters",
        ),
        (TAX.into(), "Help with my tax return", "tax-letters"),
        (TAX.into(), "Was ist eine Steuer?", "factual-qa"),
        (TAX.into(), "Ansteuerung, Einspruch", "factual-qa"),
        (law, "Einspruch zur Steuer", "law"),
        (rent.into(), "Wohnung in München", "rent"),
    ]
}

#[test]
fn table_of_benchmark_v2_d10() {
    for (categories, input, category) in d10_rows() {
        assert_detected(&snapshot(&categories), &[(input, category)]);
    }
}

#[test]
fn a_repeated_term_counts_once() {
    assert_detected(
        &snapshot(TAX),
        &[
            ("steuer steuer Steuer STEUER", "factual-qa"),
            ("steuer einspruch steuer", "tax-letters"),
        ],
    );
}

#[test]
fn a_term_with_a_space_counts_two() {
    assert_detected(
        &snapshot(TAX),
        &[
            ("my tax return", "tax-letters"),
            // Only a space joins the words of the term.
            ("my tax\nreturn", "factual-qa"),
            ("my tax  return", "factual-qa"),
        ],
    );
    // 2 points of one term beat 2 of two only by name, 3 of three beat both.
    let three = r#""a-b":{"terms":["tax return"]},"c-d":{"terms":["tax","return","help"]}"#;
    assert_detected(
        &snapshot(three),
        &[("tax return", "a-b"), ("help: tax return", "c-d")],
    );
    // A space other than U+0020 does not make a term count 2.
    assert_detected(
        &snapshot(r#""nb":{"terms":["tax\u00a0return"]}"#),
        &[("tax\u{a0}return", "factual-qa")],
    );
}

#[test]
fn a_term_matches_at_the_beginning_of_a_word_only() {
    assert_detected(
        &snapshot(TAX),
        &[
            // At the start and at the end of the input.
            ("steuer und einspruch", "tax-letters"),
            ("Einspruch: Steuer", "tax-letters"),
            ("(steuer)/einspruch", "tax-letters"),
            ("kfz-steuer_einspruch", "tax-letters"),
            ("Kfzsteuer, Einspruch", "factual-qa"),
            ("4steuer, Einspruch", "factual-qa"),
            ("ésteuer, Einspruch", "factual-qa"),
            // A combining mark belongs to its word.
            ("u\u{308}steuer, Einspruch", "factual-qa"),
            ("İsteuer, Einspruch", "factual-qa"),
            // A later occurrence at the start of a word counts.
            ("Ansteuerung der Steuer, Einspruch", "tax-letters"),
            ("einspruch steue", "factual-qa"),
        ],
    );
}

#[test]
fn a_mark_of_the_named_ranges_belongs_to_its_word() {
    let snapshot = snapshot(TAX);
    // U+036F is `Alphabetic`, so its row holds without the range too.
    for mark in [
        '\u{300}', '\u{36f}', '\u{483}', '\u{489}', '\u{1ab0}', '\u{1aff}', '\u{1dc0}', '\u{1dff}',
        '\u{20d0}', '\u{20ff}', '\u{fe20}', '\u{fe2f}',
    ] {
        let input = format!("u{mark}steuer, Einspruch");
        assert_detected(&snapshot, &[(&input, "factual-qa")]);
    }
}

#[test]
fn an_alphabetic_mark_outside_the_ranges_belongs_to_its_word() {
    assert_detected(
        &snapshot(TAX),
        &[("\u{5d0}\u{5b0}steuer, Einspruch", "factual-qa")],
    );
}

/// The known limit of D5: a mark outside the ranges that is not `Alphabetic` separates words.
#[test]
fn a_mark_outside_the_named_ranges_separates_words() {
    assert_detected(
        &snapshot(TAX),
        &[("\u{915}\u{94d}steuer, Einspruch", "tax-letters")],
    );
}

#[test]
fn equal_points_go_by_name_in_byte_order() {
    let categories = r#""b":{"terms":["one","two"]},"a_b":{"terms":["one","two"]},"a-b":{"terms":["one","two"]},"a1":{"terms":["one","two","three"]}"#;
    assert_detected(
        &snapshot(categories),
        &[("one two", "a-b"), ("one two three", "a1")],
    );
}

#[test]
fn terms_that_begin_alike_all_count() {
    let categories =
        r#""x":{"terms":["abc","abcdef","abd"]},"y":{"terms":["abcde","abcx","ab d"]}"#;
    assert_detected(
        &snapshot(categories),
        &[
            ("abcdefg", "x"),
            ("abcd abd", "x"),
            ("abcdzz", "factual-qa"),
            ("abe abd", "factual-qa"),
            ("abcx abc abd", "x"),
            ("ab d", "y"),
        ],
    );
}

#[test]
fn own_category_without_terms_never_matches() {
    assert_detected(
        &snapshot(r#""aaa":{},"bbb":{"terms":[]},"tax":{"terms":["steuer","amt"]}"#),
        &[("aaa bbb", "factual-qa"), ("Steueramt amt", "tax")],
    );
    assert_detected(&snapshot(r#""aaa":{}"#), &[("aaa aaa", "factual-qa")]);
}

#[test]
fn an_unknown_field_beside_the_terms_changes_nothing() {
    for (categories, input, category) in d10_rows() {
        let later = categories.replace(
            r#"{"terms""#,
            r#"{"examples":["Was ist eine Steuer?"],"description":"tax return","terms""#,
        );
        assert_ne!(later, categories);
        let later = format!(r#"{later},"empty":{{}}"#);
        assert_detected(&snapshot(&later), &[(input, category)]);
    }
}

#[test]
fn own_categories_come_before_the_keywords() {
    let snapshot = snapshot(TAX);
    let detected = detect_category(
        "python code for my tax return",
        &snapshot,
        &KeywordClassifier,
    );
    assert_eq!(detected.as_str(), "tax-letters");
    assert_eq!(
        detect_category("python code", &snapshot, &KeywordClassifier),
        Detected::Classified(Coding)
    );
}
