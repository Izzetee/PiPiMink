//! The keyword classifier of design D5 of router-decision-api.

use pipimink_router_core::classify::{Category, Classifier, KeywordClassifier};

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
