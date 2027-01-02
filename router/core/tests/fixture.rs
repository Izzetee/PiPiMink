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

#[derive(PartialEq)]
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

/// A failure names the path of a field with a fixed message, never a key or value read from the file.
type Checked<T> = Result<T, String>;

fn object<'a>(value: &'a Json, path: &str) -> Checked<&'a BTreeMap<String, Json>> {
    match value {
        Json::Object(object) => Ok(object),
        _ => Err(format!("{path}: not an object")),
    }
}

/// An object with exactly these keys, given in alphabetical order.
fn record<'a>(value: &'a Json, path: &str, keys: &[&str]) -> Checked<&'a BTreeMap<String, Json>> {
    let object = object(value, path)?;
    require(
        object.keys().eq(keys.iter()),
        path,
        "missing or unknown field",
    )?;
    Ok(object)
}

fn text<'a>(value: &'a Json, path: &str) -> Checked<&'a String> {
    match value {
        Json::Text(text) => Ok(text),
        _ => Err(format!("{path}: not a string")),
    }
}

fn texts<'a>(value: &'a Json, path: &str) -> Checked<Vec<&'a String>> {
    match value {
        Json::List(list) => list.iter().map(|item| text(item, path)).collect(),
        _ => Err(format!("{path}: not a list")),
    }
}

fn number(value: &Json, path: &str, min: f64, max: f64) -> Checked<f64> {
    match value {
        Json::Number(number) if (min..=max).contains(number) => Ok(*number),
        _ => Err(format!("{path}: not a number in range")),
    }
}

fn require(holds: bool, path: &str, message: &str) -> Checked<()> {
    if holds {
        Ok(())
    } else {
        Err(format!("{path}: {message}"))
    }
}

fn check(content: &str) -> Checked<()> {
    let mut rest = content;
    let document = value(&mut rest).ok_or("document: not JSON, or a key is used twice")?;
    require(rest.trim().is_empty(), "document", "text after the end")?;
    let document = record(
        &document,
        "document",
        &[
            "categories",
            "clients",
            "default_profile",
            "models",
            "profiles",
            "schema",
        ],
    )?;
    number(&document["schema"], "schema", 1.0, 1.0)?;

    let categories = record(&document["categories"], "categories", &CATEGORIES)?;
    for category in categories.values() {
        record(category, "categories[]", &[])?;
    }

    let models = object(&document["models"], "models")?;
    require(models.len() == 6, "models", "not six models")?;
    let mut without_results = 0;
    for (m, model) in models.values().enumerate() {
        let path = format!("models[{m}]");
        let model = record(model, &path, &["benchmarks", "strengths", "weaknesses"])?;
        texts(&model["strengths"], &format!("{path}.strengths"))?;
        texts(&model["weaknesses"], &format!("{path}.weaknesses"))?;
        let path = format!("{path}.benchmarks");
        let benchmarks = object(&model["benchmarks"], &path)?;
        without_results += usize::from(benchmarks.is_empty());
        for (b, (category, result)) in benchmarks.iter().enumerate() {
            let path = format!("{path}[{b}]");
            require(
                CATEGORIES.contains(&category.as_str()),
                &path,
                "unknown category",
            )?;
            let result = record(
                result,
                &path,
                &["last_run_at", "latency_ms", "margin", "results", "score"],
            )?;
            for field in ["score", "margin"] {
                number(&result[field], &format!("{path}.{field}"), 0.0, 1.0)?;
            }
            for (field, min) in [("results", 2.0), ("latency_ms", 1.0)] {
                let path = format!("{path}.{field}");
                let count = number(&result[field], &path, min, 1_000_000.0)?;
                require(count.fract() == 0.0, &path, "not a whole number")?;
            }
            text(&result["last_run_at"], &format!("{path}.last_run_at"))?;
        }
    }
    require(
        without_results == 1,
        "models",
        "not one model without results",
    )?;

    let profiles = object(&document["profiles"], "profiles")?;
    for (p, profile) in profiles.values().enumerate() {
        let path = format!("profiles[{p}]");
        let keys = ["default_model", "models", "reasoning_effort"];
        let profile = record(profile, &path, &keys)?;
        let allowed = texts(&profile["models"], &format!("{path}.models"))?;
        require(
            allowed.len() == models.len() && models.keys().all(|m| allowed.contains(&m)),
            &format!("{path}.models"),
            "not every model once",
        )?;
        let default = text(&profile["default_model"], &format!("{path}.default_model"))?;
        require(
            allowed.contains(&default),
            &format!("{path}.default_model"),
            "not a model of the profile",
        )?;
        text(
            &profile["reasoning_effort"],
            &format!("{path}.reasoning_effort"),
        )?;
    }
    let default = text(&document["default_profile"], "default_profile")?;
    require(
        profiles.contains_key(default),
        "default_profile",
        "unknown profile",
    )?;
    for profile in object(&document["clients"], "clients")?.values() {
        require(
            profiles.contains_key(text(profile, "clients[]")?),
            "clients[]",
            "unknown profile",
        )?;
    }
    Ok(())
}

#[allow(clippy::expect_used, reason = "test helper")]
fn fixture() -> String {
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("../testdata/eval/models.json");
    std::fs::read_to_string(path).expect("models.json cannot be read")
}

#[test]
fn model_fixture() {
    assert_eq!(check(&fixture()), Ok(()));
}

#[test]
fn a_finding_names_the_field_and_no_value() {
    let content = fixture();
    for (from, to, finding) in [
        (r#""schema": 1"#, r#""schema": "marker""#, "schema:"),
        (r#""schema""#, r#""marker""#, "document:"),
        (
            r#""default_profile": "all""#,
            r#""default_profile": "marker""#,
            "default_profile:",
        ),
        (r#""eval": "all""#, r#""eval": "marker""#, "clients[]:"),
        (
            r#""default_model": "m-a""#,
            r#""default_model": "marker""#,
            "profiles[0].default_model:",
        ),
        (r#""m-f"]"#, r#""marker"]"#, "profiles[0].models:"),
        (r#", "reasoning_effort": """#, "", "profiles[0]: missing"),
        (
            r#""weaknesses": []"#,
            r#""weaknesses": "marker""#,
            "models[0].weaknesses:",
        ),
        (
            r#""coding": {"score""#,
            r#""marker": {"score""#,
            "unknown category",
        ),
        (r#""score": 0.80"#, r#""score": "marker""#, ".score:"),
        (r#""results": 20"#, r#""results": 2.5"#, ".results:"),
        (
            r#""last_run_at": "2026-12-01T08:00:00Z""#,
            r#""last_run_at": 12345"#,
            ".last_run_at:",
        ),
    ] {
        let changed = content.replacen(from, to, 1);
        assert_ne!(changed, content, "{finding}");
        let message = check(&changed).expect_err(finding);
        assert!(message.contains(finding), "{finding}");
        assert!(
            !message.contains("marker") && !message.contains("12345") && !message.contains("2.5"),
            "{finding}"
        );
    }
}
