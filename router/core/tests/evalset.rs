//! The evaluation sets of `router/testdata/eval/` (design D18 of router-decision-api).
//!
//! The final test prompts stay unseen by whoever tunes or trains, and those people run this test: a failure names
//! file, line and id, never a value read from a line.

use std::collections::{BTreeMap, BTreeSet, HashMap};
use std::path::Path;

const LABELS: [&str; 8] = [
    "coding",
    "coding-security",
    "reasoning",
    "summarization",
    "instruction-following",
    "creative-writing",
    "factual-qa",
    "general",
];
const MAX_CHARS: usize = 600;

struct Set {
    file: &'static str,
    /// Languages of the file, each with the number of prompts per label.
    counts: &'static [(&'static str, usize)],
}

const SETS: &[Set] = &[
    Set {
        file: "train.jsonl",
        counts: &[("de", 60), ("en", 60)],
    },
    Set {
        file: "prompts.jsonl",
        counts: &[("de", 20), ("en", 20)],
    },
    Set {
        file: "tune.jsonl",
        counts: &[("de", 10), ("en", 10)],
    },
];

struct Prompt {
    id: String,
    lang: String,
    category: String,
    text: String,
}

/// When two texts count as the same: case, umlaut spelling, punctuation and spacing do not matter.
fn normalise(text: &str) -> String {
    let folded = text
        .to_lowercase()
        .replace('ä', "ae")
        .replace('ö', "oe")
        .replace('ü', "ue")
        .replace('ß', "ss");
    folded.chars().filter(|c| c.is_alphanumeric()).collect()
}

/// Reads one JSON string and returns it with the rest of the line.
fn string(input: &str) -> Option<(String, &str)> {
    let mut chars = input.strip_prefix('"')?.chars();
    let mut value = String::new();
    loop {
        match chars.next()? {
            '"' => return Some((value, chars.as_str())),
            '\\' => value.push(match chars.next()? {
                '"' => '"',
                '\\' => '\\',
                '/' => '/',
                'b' => '\u{8}',
                'f' => '\u{c}',
                'n' => '\n',
                'r' => '\r',
                't' => '\t',
                'u' => {
                    let rest = chars.as_str();
                    let hex = rest.get(..4)?;
                    if !hex.bytes().all(|b| b.is_ascii_hexdigit()) {
                        return None;
                    }
                    chars = rest.get(4..)?.chars();
                    // Surrogate halves are refused: such characters are written as they are.
                    char::from_u32(u32::from_str_radix(hex, 16).ok()?)?
                }
                _ => return None,
            }),
            c if c < ' ' => return None,
            c => value.push(c),
        }
    }
}

/// The line format of D18: one object with exactly these four strings, in this order and without spaces between.
fn parse(line: &str) -> Option<Prompt> {
    let (id, rest) = string(line.strip_prefix(r#"{"id":"#)?)?;
    let (lang, rest) = string(rest.strip_prefix(r#","lang":"#)?)?;
    let (category, rest) = string(rest.strip_prefix(r#","category":"#)?)?;
    let (text, rest) = string(rest.strip_prefix(r#","text":"#)?)?;
    (rest == "}").then_some(Prompt {
        id,
        lang,
        category,
        text,
    })
}

/// Every finding in the files, given as (set, content).
fn check(files: &[(&Set, String)]) -> Vec<String> {
    let mut findings = Vec::new();
    let mut texts: HashMap<String, String> = HashMap::new();
    for (set, content) in files {
        let mut expected = BTreeSet::new();
        for &(lang, count) in set.counts {
            for label in LABELS {
                expected.extend((1..=count).map(|n| format!("{lang}-{label}-{n:02}")));
            }
        }
        let mut seen = BTreeMap::new();
        for (number, line) in content.lines().enumerate() {
            let at = format!("{} line {}", set.file, number + 1);
            let Some(prompt) = parse(line) else {
                findings.push(format!("{at}: not in the line format"));
                continue;
            };
            // An id that is not expected could hold anything, so it is not named.
            if !expected.contains(&prompt.id) {
                findings.push(format!("{at}: id outside the expected ids"));
                continue;
            }
            let name = format!("{} {}", set.file, prompt.id);
            if seen.insert(prompt.id.clone(), ()).is_some() {
                findings.push(format!("{name}: id used twice"));
            }
            if !LABELS.contains(&prompt.category.as_str()) {
                findings.push(format!("{name}: unknown label"));
            }
            if prompt.id.rsplit_once('-').map(|(head, _)| head)
                != Some(format!("{}-{}", prompt.lang, prompt.category).as_str())
            {
                findings.push(format!("{name}: id does not match lang and category"));
            }
            if prompt.text.chars().count() > MAX_CHARS {
                findings.push(format!("{name}: longer than {MAX_CHARS} characters"));
            }
            let normalised = normalise(&prompt.text);
            if normalised.is_empty() {
                findings.push(format!("{name}: no text"));
            } else if let Some(other) = texts.get(&normalised) {
                findings.push(format!("{name}: same normalised text as {other}"));
            } else {
                texts.insert(normalised, name);
            }
        }
        findings.extend(
            expected
                .iter()
                .filter(|id| !seen.contains_key(*id))
                .map(|id| format!("{} {id}: missing", set.file)),
        );
    }
    findings
}

#[test]
fn evaluation_sets() {
    let directory = Path::new(env!("CARGO_MANIFEST_DIR")).join("../testdata/eval");
    let files: Vec<_> = SETS
        .iter()
        .map(|set| {
            let content = std::fs::read_to_string(directory.join(set.file));
            assert!(content.is_ok(), "{}: cannot be read as UTF-8", set.file);
            (set, content.unwrap_or_default())
        })
        .collect();
    let findings = check(&files);
    assert!(findings.is_empty(), "{}", findings.join("\n"));
}

const SAMPLE: Set = Set {
    file: "sample",
    counts: &[("de", 1)],
};

fn line(id: &str, category: &str, text: &str) -> String {
    format!(r#"{{"id":"{id}","lang":"de","category":"{category}","text":"{text}"}}"#)
}

fn sample() -> Vec<String> {
    LABELS
        .iter()
        .map(|label| line(&format!("de-{label}-01"), label, &format!("marker {label}")))
        .collect()
}

#[test]
fn a_complete_set_has_no_finding() {
    assert_eq!(
        check(&[(&SAMPLE, sample().join("\n"))]),
        Vec::<String>::new()
    );
}

#[test]
fn each_rule_is_checked_and_no_value_is_named() {
    let long = "x".repeat(MAX_CHARS + 1);
    let bad = [
        ("marker", "not in the line format"),
        (
            &line("marker", "coding", "a"),
            "id outside the expected ids",
        ),
        (&line("de-coding-01", "coding", "a"), "id used twice"),
        (&line("de-coding-01", "marker", "b"), "unknown label"),
        (&line("de-coding-01", "general", "c"), "does not match"),
        (&line("de-coding-01", "coding", &long), "longer than"),
        (&line("de-coding-01", "coding", " ?! "), "no text"),
        (
            &line("de-coding-01", "coding", "MARKER,  general!"),
            "same normalised text as sample",
        ),
    ];
    for (added, finding) in bad {
        let mut lines = sample();
        lines.push(added.to_string());
        let findings = check(&[(&SAMPLE, lines.join("\n"))]).join("\n");
        assert!(findings.contains(finding), "{finding}");
        assert!(!findings.to_lowercase().contains("marker"), "{finding}");
    }
}

#[test]
fn a_missing_id_and_a_text_of_another_file_are_found() {
    let mut lines = sample();
    let all = lines.join("\n");
    lines.pop();
    let findings = check(&[(&SAMPLE, lines.join("\n")), (&SAMPLE, all)]);
    assert!(findings.contains(&"sample de-general-01: missing".to_string()));
    assert!(
        findings.contains(
            &"sample de-coding-01: same normalised text as sample de-coding-01".to_string()
        )
    );
}

#[test]
fn normalisation_and_escapes() {
    assert_eq!(normalise("  Löse: DIE_Maße!\n"), "loesediemasse");
    let parsed = parse(&line("i", "c", r#"a\n\"b\" \u00e4"#));
    assert_eq!(parsed.map(|p| p.text), Some("a\n\"b\" ä".to_string()));
    assert!(parse(&line("i", "c", r"\x")).is_none());
    assert!(parse(&line("i", "c", "a\tb")).is_none());
}

#[test]
fn punctuation_and_spacing_inside_a_token_do_not_matter() {
    for (first, second) in [
        ("abc-def ghi", "abcdef ghi"),
        ("a.b.c d", "ABC d"),
        ("zero width", "zerowidth"),
        ("x_y(z)", "xy z"),
    ] {
        assert_eq!(normalise(first), normalise(second), "{first}");
    }
    let mut lines = sample();
    lines.push(line("de-coding-01", "coding", "mar-ker gene.ral"));
    let findings = check(&[(&SAMPLE, lines.join("\n"))]).join("\n");
    assert!(findings.contains("same normalised text as sample de-general-01"));
    assert!(!findings.contains("mar-ker"));
}
