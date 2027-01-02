//! Structure of the synthetic snapshot `router/testdata/eval/models.json` (design D14 and D18 of router-decision-api).
//! The core has no dependency yet, so this file reads the JSON itself.

use std::collections::BTreeMap;
use std::path::Path;

const CATEGORIES: [&str; 7] = [
    "coding",
    "coding-security",
    "creative-writing",
    "factual-qa",
    "instruction-following",
    "reasoning",
    "summarization",
];

#[derive(Debug, PartialEq)]
enum Json {
    Number(f64),
    Text(String),
    List(Vec<Json>),
    Object(BTreeMap<String, Json>),
}

/// Reads the subset the fixture uses: no escapes, no `true`, `false` or `null`. A repeated key is refused.
fn value(input: &mut &str) -> Option<Json> {
    *input = input.trim_start();
    let first = input.chars().next()?;
    match first {
        '"' => {
            let (text, rest) = input.get(1..)?.split_once('"')?;
            *input = rest;
            (!text.contains('\\')).then(|| Json::Text(text.to_string()))
        }
        '{' | '[' => {
            let close = if first == '{' { '}' } else { ']' };
            *input = input.get(1..)?;
            let (mut list, mut object) = (Vec::new(), BTreeMap::new());
            let mut more = !eat(input, close);
            while more {
                if first == '{' {
                    let Json::Text(key) = value(input)? else {
                        return None;
                    };
                    if !eat(input, ':') || object.insert(key, value(input)?).is_some() {
                        return None;
                    }
                } else {
                    list.push(value(input)?);
                }
                more = eat(input, ',');
                if !more && !eat(input, close) {
                    return None;
                }
            }
            Some(if first == '{' {
                Json::Object(object)
            } else {
                Json::List(list)
            })
        }
        _ => {
            let end = input
                .find(|c: char| !c.is_ascii_digit() && c != '.' && c != '-')
                .unwrap_or(input.len());
            let (number, rest) = input.split_at(end);
            *input = rest;
            number.parse().ok().map(Json::Number)
        }
    }
}

fn eat(input: &mut &str, expected: char) -> bool {
    match input.trim_start().strip_prefix(expected) {
        Some(rest) => {
            *input = rest;
            true
        }
        None => false,
    }
}

#[allow(clippy::panic, reason = "test helper")]
fn object(value: &Json) -> &BTreeMap<String, Json> {
    match value {
        Json::Object(object) => object,
        other => panic!("not an object: {other:?}"),
    }
}

#[allow(clippy::panic, reason = "test helper")]
fn number(value: &Json) -> f64 {
    match value {
        Json::Number(number) => *number,
        other => panic!("not a number: {other:?}"),
    }
}

#[test]
fn model_fixture() {
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("../testdata/eval/models.json");
    let content = std::fs::read_to_string(path).expect("models.json cannot be read");
    let mut rest = content.as_str();
    let document = value(&mut rest).expect("not JSON, or a key is used twice");
    assert!(rest.trim().is_empty(), "text after the document");

    let document = object(&document);
    assert_eq!(number(&document["schema"]), 1.0);
    let categories = object(&document["categories"]);
    assert!(categories.keys().eq(CATEGORIES.iter()), "categories");
    assert!(categories.values().all(|c| object(c).is_empty()));

    let models = object(&document["models"]);
    assert_eq!(models.len(), 6);
    let mut without_results = 0;
    for (name, model) in models {
        let benchmarks = object(&object(model)["benchmarks"]);
        without_results += usize::from(benchmarks.is_empty());
        for (category, result) in benchmarks {
            let at = format!("{name} {category}");
            assert!(CATEGORIES.contains(&category.as_str()), "{at}");
            let result = object(result);
            for field in ["score", "margin"] {
                assert!(
                    (0.0..=1.0).contains(&number(&result[field])),
                    "{at} {field}"
                );
            }
            let results = number(&result["results"]);
            assert!((2.0..=1_000_000.0).contains(&results), "{at} results");
            assert_eq!(results.fract(), 0.0, "{at} results");
            let latency = number(&result["latency_ms"]);
            assert!(latency > 0.0 && latency.fract() == 0.0, "{at} latency_ms");
            let Json::Text(run) = &result["last_run_at"] else {
                panic!("{at} last_run_at");
            };
            assert!(run.len() == 20 && run.ends_with('Z'), "{at} last_run_at");
        }
    }
    assert_eq!(without_results, 1);

    let profiles = object(&document["profiles"]);
    for (name, profile) in profiles {
        let profile = object(profile);
        let Json::List(allowed) = &profile["models"] else {
            panic!("{name} models");
        };
        let listed = |model: &Json| matches!(model, Json::Text(m) if models.contains_key(m));
        assert_eq!(allowed.len(), models.len(), "{name}");
        assert!(allowed.iter().all(listed), "{name}");
        assert!(
            models
                .keys()
                .all(|m| allowed.contains(&Json::Text(m.clone()))),
            "{name}"
        );
        assert!(allowed.contains(&profile["default_model"]), "{name}");
    }
    for profile in object(&document["clients"]).values() {
        assert!(matches!(profile, Json::Text(p) if profiles.contains_key(p)));
    }
}
