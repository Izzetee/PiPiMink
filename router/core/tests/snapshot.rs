//! Parsing and validation of the snapshot (design D14 of router-decision-api).
#![allow(
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing,
    reason = "test helpers"
)]

use std::marker::PhantomData;
use std::path::Path;

use pipimink_router_core::snapshot::{
    BenchmarkResult, CategoryEntry, Document, ErrorKind, MAX_DEPTH, MAX_DOCUMENT_BYTES, Model,
    Place, Profile, Snapshot, SnapshotError, Timestamp,
};
use serde::de::DeserializeOwned;
use serde_json::{Map, Value, json};

use ErrorKind::{
    Duplicate, InvalidName, InvalidTime, InvalidValue, MissingField, NotAnObject, NumberOutOfRange,
    OutOfRange, RepeatedKey, Syntax, TermsOnBuiltIn, TooDeep, TooFew, TooLarge, TooLong, TooMany,
    TooShort, TrailingData, UnknownReference, UnnamedModel, UnsupportedSchema, WrongType,
};

fn testdata(file: &str) -> Vec<u8> {
    let path = Path::new(env!("CARGO_MANIFEST_DIR"))
        .join("../testdata")
        .join(file);
    std::fs::read(path).expect("test data cannot be read")
}

/// One profile, one client, one model with one result, one built-in and one own category.
fn base() -> Value {
    json!({
        "schema": 1,
        "default_profile": "",
        "profiles": {"p": {"models": ["m"], "default_model": "m", "reasoning_effort": ""}},
        "clients": {"c": "p"},
        "models": {"m": model()},
        "categories": {"coding": {}, "own": {"terms": ["abc"]}}
    })
}

fn model() -> Value {
    json!({
        "strengths": ["s"],
        "weaknesses": ["w"],
        "benchmarks": {"coding": {
            "score": 0.5, "margin": 0.5, "results": 5, "latency_ms": 100,
            "last_run_at": "2026-12-01T08:00:00Z"
        }}
    })
}

fn load(document: &Value) -> Result<Snapshot, SnapshotError> {
    Snapshot::from_bytes(&serde_json::to_vec(document).expect("test JSON"))
}

fn kind(result: Result<Snapshot, SnapshotError>) -> Option<ErrorKind> {
    result.err().map(|error| error.kind)
}

/// `base` with the value at the JSON pointer replaced.
fn with(pointer: &str, value: Value) -> Value {
    let mut document = base();
    *document.pointer_mut(pointer).expect("pointer") = value;
    document
}

#[track_caller]
fn accepts(document: &Value) {
    assert_eq!(kind(load(document)), None);
}

#[track_caller]
fn rejects(document: &Value, expected: ErrorKind) {
    assert_eq!(kind(load(document)), Some(expected));
}

#[track_caller]
fn rejects_text(text: &str, expected: ErrorKind) {
    assert_eq!(kind(Snapshot::from_bytes(text.as_bytes())), Some(expected));
}

fn keyed(count: usize, value: &Value, key: impl Fn(usize) -> String) -> Value {
    Value::Object(
        (0..count)
            .map(|i| (key(i), value.clone()))
            .collect::<Map<_, _>>(),
    )
}

#[test]
fn base_loads() {
    accepts(&base());
}

#[test]
fn the_contract_file_loads() {
    let snapshot =
        Snapshot::from_bytes(&testdata("contract/snapshot-v1.json")).expect("contract file");
    let document = snapshot.document();
    assert_eq!(document.schema, 1);
    assert_eq!(document.default_profile, "standard");
    assert_eq!(document.clients["editor"], "code");
    let code = &document.profiles["code"];
    assert_eq!(
        code.models,
        [
            "backend/model-b",
            "backend/model-a",
            "backend/model-offline"
        ]
    );
    assert_eq!(code.default_model, "backend/model-a");
    assert_eq!(code.reasoning_effort, "high");
    assert_eq!(document.profiles["standard"].reasoning_effort, "");

    let a = &document.models["backend/model-a"];
    for tag in ["code-generation", "step-by-step-reasoning"] {
        assert!(a.strength_contains(tag) && !a.weakness_contains(tag));
    }
    let coding = a.benchmark("coding").expect("coding");
    assert_eq!(
        (coding.score, coding.margin, coding.results),
        (0.91, 0.03, 20)
    );
    assert_eq!(coding.latency_ms, Some(840));
    assert_eq!(coding.last_run_at.unix_seconds(), 1_796_112_000);
    assert_eq!(a.benchmark("tax-letters").expect("own").latency_ms, None);
    assert!(
        document.models["backend/model-c"]
            .benchmarks()
            .next()
            .is_none()
    );

    assert_eq!(document.categories.len(), 4);
    assert_eq!(document.categories["coding"].terms, None);
    assert_eq!(document.categories["recipes"].terms, None);
    assert_eq!(
        document.categories["tax-letters"].terms.as_deref(),
        Some(
            &[
                "einspruch".to_owned(),
                "steuererklärung".into(),
                "tax return".into()
            ][..]
        )
    );
}

/// The deterministic form: one line without spaces between tokens and without a final newline.
#[test]
fn the_contract_file_is_compact() {
    let content = testdata("contract/snapshot-v1.json");
    let text = std::str::from_utf8(&content).expect("UTF-8");
    assert!(!text.contains('\n') && !text.contains(": ") && !text.contains(", "));
    let value: Value = serde_json::from_str(text).expect("JSON");
    // `Value` sorts every object, so only the length can be compared with the fixed field order.
    assert_eq!(
        serde_json::to_string(&value).expect("JSON").len(),
        text.len()
    );
}

#[test]
fn the_evaluation_fixture_loads() {
    let snapshot = Snapshot::from_bytes(&testdata("eval/models.json")).expect("models.json");
    assert_eq!(snapshot.document().models.len(), 6);
}

#[test]
fn schema_versions() {
    accepts(&with("/schema", json!(1)));
    // Schema 1 is the first: there is no previous version to accept.
    for other in [0_u64, 2, 99, u64::MAX] {
        rejects(&with("/schema", json!(other)), UnsupportedSchema);
    }
    for wrong in [json!(1.0), json!("1"), json!(-1), json!(null)] {
        assert!(matches!(
            kind(load(&with("/schema", wrong))),
            Some(ErrorKind::WrongType | ErrorKind::OutOfRange)
        ));
    }
    // A later schema may change any field, so it is reported as unsupported and not by its shape.
    rejects_text(r#"{"schema":2,"profiles":[]}"#, UnsupportedSchema);
    rejects_text("{}", MissingField);
}

#[test]
fn not_an_object() {
    for text in ["[]", "1", "\"a\"", "null", "true", " [1]"] {
        rejects_text(text, NotAnObject);
    }
    rejects_text("", Syntax);
    rejects_text("{", Syntax);
    assert_eq!(
        kind(Snapshot::from_bytes(b"{\"a\":\"\xff\"}")),
        Some(Syntax)
    );
}

/// Every field of the document must be there, and with its type; a list is never taken for an object.
#[test]
fn missing_fields_and_wrong_types() {
    let benchmark = "/models/m/benchmarks/coding";
    for (parent, fields) in [
        (
            "",
            &[
                "schema",
                "default_profile",
                "profiles",
                "clients",
                "models",
                "categories",
            ][..],
        ),
        (
            "/profiles/p",
            &["models", "default_model", "reasoning_effort"][..],
        ),
        ("/models/m", &["strengths", "weaknesses", "benchmarks"][..]),
        (
            benchmark,
            &["score", "margin", "results", "latency_ms", "last_run_at"][..],
        ),
    ] {
        for field in fields {
            let mut document = base();
            let object = document.pointer_mut(parent).expect("parent");
            object.as_object_mut().expect("object").remove(*field);
            rejects(&document, MissingField);
            if *field != "schema" {
                rejects(&with(&format!("{parent}/{field}"), json!(true)), WrongType);
            }
        }
    }
    for pointer in [
        "/profiles",
        "/profiles/p",
        "/clients",
        "/models",
        "/models/m",
        "/models/m/benchmarks",
        benchmark,
        "/categories",
        "/categories/coding",
    ] {
        rejects(&with(pointer, json!([])), WrongType);
    }
    rejects(&with(benchmark, json!([0.5, 0.5, 5, null, "x"])), WrongType);
    rejects(&with("/profiles/p", json!([["m"], "m", ""])), WrongType);
    rejects(&with("/clients/c", json!(1)), WrongType);
    rejects(&with("/profiles/p/models", json!([1])), WrongType);
    rejects(&with("/models/m/strengths", json!([null])), WrongType);
    rejects(&with("/categories/own/terms", json!(null)), WrongType);
    rejects(&with("/categories/own/terms", json!("abc")), WrongType);
    rejects(
        &with(&format!("{benchmark}/results"), json!(2.5)),
        WrongType,
    );
    rejects(
        &with(&format!("{benchmark}/latency_ms"), json!(1.5)),
        WrongType,
    );
    accepts(&with(&format!("{benchmark}/latency_ms"), json!(null)));
}

#[test]
fn repeated_keys() {
    for text in [
        r#"{"schema":1,"schema":1}"#,
        r#"{"clients":{"c":"p","c":"p"}}"#,
        r#"{"models":{"m":{},"m":{}}}"#,
        // An escape does not make another key.
        r#"{"clients":{"c":"p","\u0063":"p"}}"#,
        // Also below a field that is ignored.
        r#"{"later":[{"a":1,"a":2}]}"#,
        r#"{"later":1,"later":2}"#,
    ] {
        rejects_text(text, RepeatedKey);
    }
}

#[test]
fn trailing_data() {
    let text = base().to_string();
    for tail in ["x", "{}", "1", ",", "\0"] {
        rejects_text(&format!("{text}{tail}"), TrailingData);
    }
    assert_eq!(
        kind(Snapshot::from_bytes(format!("{text} \n").as_bytes())),
        None
    );
}

#[test]
fn nesting() {
    // The document is level 1, so `arrays` more make `arrays + 1` levels.
    let nested = |arrays: usize| {
        let text = base().to_string();
        let open = "[".repeat(arrays);
        let close = "]".repeat(arrays);
        format!("{{\"later\":{open}{close},{}", &text[1..])
    };
    assert_eq!(MAX_DEPTH, 127);
    assert_eq!(
        kind(Snapshot::from_bytes(nested(MAX_DEPTH - 1).as_bytes())),
        None
    );
    rejects_text(&nested(MAX_DEPTH), TooDeep);
    rejects_text(&"[".repeat(1_000_000), NotAnObject);
    rejects_text(&format!("{{\"a\":{}", "[".repeat(1_000_000)), TooDeep);
    rejects_text(&"{\"a\":".repeat(1_000_000), TooDeep);
}

#[test]
fn numbers_that_are_not_finite() {
    let text = base().to_string();
    let replaced = |number: &str| text.replacen("\"score\":0.5", &format!("\"score\":{number}"), 1);
    for number in ["NaN", "Infinity", "-Infinity"] {
        rejects_text(&replaced(number), Syntax);
    }
    for number in ["1e999", "-1e999"] {
        rejects_text(&replaced(number), NumberOutOfRange);
    }
    rejects_text(r#"{"later":1e999}"#, NumberOutOfRange);

    // Validation is a step of its own and does not rely on the parser.
    for bad in [f64::NAN, f64::INFINITY, f64::NEG_INFINITY] {
        for margin in [false, true] {
            let mut document = Document::parse(text.as_bytes()).expect("base");
            let result = document
                .models
                .get_mut("m")
                .and_then(|m| m.benchmark_mut("coding"))
                .expect("result");
            if margin {
                result.margin = bad;
            } else {
                result.score = bad;
            }
            assert_eq!(kind(document.validate()), Some(OutOfRange));
        }
    }
}

#[test]
fn unknown_fields_are_ignored() {
    let mut document = base();
    for pointer in [
        "",
        "/profiles/p",
        "/models/m",
        "/models/m/benchmarks/coding",
        "/categories/coding",
        "/categories/own",
    ] {
        let object = document.pointer_mut(pointer).expect("object");
        object["later"] = json!({"any": [1.5, null, true, "x", -2]});
    }
    accepts(&document);
}

#[test]
fn document_size() {
    let mut text = base().to_string().into_bytes();
    text.resize(MAX_DOCUMENT_BYTES, b' ');
    assert_eq!(MAX_DOCUMENT_BYTES, 16 * 1024 * 1024);
    assert_eq!(kind(Snapshot::from_bytes(&text)), None);
    text.push(b' ');
    assert_eq!(kind(Snapshot::from_bytes(&text)), Some(TooLarge));
}

#[test]
fn number_of_profiles() {
    let profile = base()["profiles"]["p"].clone();
    let profiles = |count| {
        let mut document = with("/profiles", keyed(count, &profile, |i| format!("p{i}")));
        document["clients"] = json!({});
        document
    };
    rejects(&profiles(0), TooFew);
    accepts(&profiles(1));
    accepts(&profiles(100));
    rejects(&profiles(101), TooMany);
}

#[test]
fn profile_names() {
    let named = |name: &str| {
        let mut document = base();
        let profile = document["profiles"]["p"].clone();
        document["profiles"] = json!({ name: profile });
        document["clients"] = json!({"c": name});
        document
    };
    for good in ["0", "a_b-9", &"a".repeat(64)] {
        accepts(&named(good));
    }
    for bad in ["", "-a", "_a", "A", "a.b", "a b", "ä", &"a".repeat(65)] {
        rejects(&named(bad), InvalidName);
    }
}

#[test]
fn models_of_a_profile() {
    let names = |count: usize| {
        let mut list = vec!["m".to_owned()];
        list.extend((1..count).map(|i| format!("m{i}")));
        json!(list)
    };
    let mut none = with("/profiles/p/models", json!([]));
    none["models"] = json!({});
    rejects(&none, TooFew);
    accepts(&with("/profiles/p/models", names(200)));
    rejects(&with("/profiles/p/models", names(201)), TooMany);
    rejects(&with("/profiles/p/models", json!(["m", "m"])), Duplicate);
    // Names are compared exactly.
    accepts(&with("/profiles/p/models", json!(["m", "M"])));
    // A model of a profile need not be available.
    accepts(&with("/profiles/p/models", json!(["m", "gone"])));
    rejects(&with("/profiles/p/models", json!(["m", "p"])), InvalidName);
}

#[test]
fn model_names() {
    let listed = |name: &str| with("/profiles/p/models", json!(["m", name]));
    let longest = "a".repeat(200);
    for good in ["0", "A.b_c:d/e@f+g-h", &longest] {
        accepts(&listed(good));
    }
    let too_long = "a".repeat(201);
    for bad in ["", ".a", "/a", "a b", "a\"b", "a\n", "a{b", "ä", &too_long] {
        rejects(&listed(bad), InvalidName);
    }
}

#[test]
fn default_model_and_unnamed_model() {
    rejects(
        &with("/profiles/p/default_model", json!("other")),
        UnknownReference,
    );
    let mut document = base();
    document["models"]["stray"] = model();
    rejects(&document, UnnamedModel);
}

#[test]
fn reasoning_effort() {
    for good in ["", "minimal", "low", "medium", "high"] {
        accepts(&with("/profiles/p/reasoning_effort", json!(good)));
    }
    for bad in ["max", "High", " "] {
        rejects(
            &with("/profiles/p/reasoning_effort", json!(bad)),
            InvalidValue,
        );
    }
}

#[test]
fn clients() {
    let clients = |count| with("/clients", keyed(count, &json!("p"), |i| format!("c{i}")));
    accepts(&clients(0));
    accepts(&clients(10_000));
    rejects(&clients(10_001), TooMany);

    let client = |name: &str| with("/clients", json!({ name: "p" }));
    accepts(&client("x"));
    accepts(&client(&"ü".repeat(128)));
    accepts(&client("name with spaces@example.com"));
    rejects(&client(""), InvalidName);
    rejects(&client(&"ü".repeat(129)), TooLong);
    for bad in ["a\nb", "a\u{0}", "a\u{7f}", "a\u{85}"] {
        rejects(&client(bad), InvalidName);
    }
    rejects(&with("/clients/c", json!("other")), UnknownReference);
    rejects(&with("/clients/c", json!("")), UnknownReference);
}

#[test]
fn default_profile() {
    accepts(&with("/default_profile", json!("p")));
    rejects(&with("/default_profile", json!("other")), UnknownReference);
}

#[test]
fn number_of_models() {
    let build = |count: usize| {
        let mut document = base();
        let names: Vec<String> = (0..count).map(|i| format!("m{i}")).collect();
        let mut profiles = Map::new();
        for (p, chunk) in names.chunks(200).take(100).enumerate() {
            profiles.insert(
                format!("p{p}"),
                json!({"models": chunk, "default_model": chunk[0], "reasoning_effort": ""}),
            );
        }
        document["profiles"] = Value::Object(profiles);
        document["clients"] = json!({});
        let empty = json!({"strengths": [], "weaknesses": [], "benchmarks": {}});
        document["models"] = keyed(count, &empty, |i| format!("m{i}"));
        document
    };
    accepts(&build(20_000));
    rejects(&build(20_001), TooMany);
}

#[test]
fn scores_margins_results_and_latency() {
    let field =
        |name: &str, value: Value| with(&format!("/models/m/benchmarks/coding/{name}"), value);
    for name in ["score", "margin"] {
        for good in [json!(0), json!(0.0), json!(1), json!(1.0)] {
            accepts(&field(name, good));
        }
        for bad in [json!(-0.000_001), json!(1.000_001), json!(7)] {
            rejects(&field(name, bad), OutOfRange);
        }
    }
    accepts(&field("results", json!(0)));
    accepts(&field("results", json!(1_000_000)));
    rejects(&field("results", json!(1_000_001)), OutOfRange);
    rejects(&field("results", json!(-1)), OutOfRange);
    accepts(&field("latency_ms", json!(1)));
    accepts(&field("latency_ms", json!(u32::MAX)));
    rejects(
        &field("latency_ms", json!(u64::from(u32::MAX) + 1)),
        OutOfRange,
    );
    rejects(&field("latency_ms", json!(0)), OutOfRange);
    rejects(&field("latency_ms", json!(-1)), OutOfRange);
}

/// D14: one form only, UTC and whole seconds.
#[test]
fn times() {
    let time = |text: &str| with("/models/m/benchmarks/coding/last_run_at", json!(text));
    for (text, seconds) in [
        ("1970-01-01T00:00:00Z", 0),
        ("1969-12-31T23:59:59Z", -1),
        ("2024-02-29T00:00:00Z", 1_709_164_800),
        ("2000-02-29T00:00:00Z", 951_782_400),
        ("2026-12-01T23:59:59Z", 1_796_169_599),
    ] {
        let snapshot = load(&time(text)).expect(text);
        let model = &snapshot.document().models["m"];
        assert_eq!(
            model
                .benchmark("coding")
                .expect("coding")
                .last_run_at
                .unix_seconds(),
            seconds
        );
    }
    for bad in [
        "",
        "2026-12-01",
        "2026-12-01T08:00:00",
        "2026-12-01 08:00:00Z",
        "2026-12-01t08:00:00Z",
        "2026-12-01T08:00:00z",
        "2026-12-01T08:00:00+00:00",
        "2026-12-01T08:00:00-00:00",
        "1970-01-01T01:30:00+01:30",
        "2026-12-01T08:00:00.0Z",
        "2026-12-01T08:00:00.999999999Z",
        "2016-12-31T23:59:60Z",
        "2026-00-01T08:00:00Z",
        "2026-13-01T08:00:00Z",
        "2026-12-00T08:00:00Z",
        "2026-12-32T08:00:00Z",
        "2026-04-31T08:00:00Z",
        "2026-02-29T08:00:00Z",
        "1900-02-29T08:00:00Z",
        "2026-12-01T24:00:00Z",
        "2026-12-01T08:60:00Z",
        "2026-12-01T08:00:00Zx",
        "+026-12-01T08:00:00Z",
        "2026-1é-01T08:00:00Z",
    ] {
        assert_eq!(Timestamp::parse(bad), None, "{bad}");
        rejects(&time(bad), InvalidTime);
    }
}

#[test]
fn numbers_in_unknown_fields() {
    let text = base().to_string();
    let with_later = |number: &str| format!("{{\"later\":{number},{}", &text[1..]);
    assert_eq!(
        kind(Snapshot::from_bytes(with_later("1e300").as_bytes())),
        None
    );
    rejects_text(&with_later("1e999"), NumberOutOfRange);
}

#[test]
fn schema_numbers() {
    let text = base().to_string();
    let schema = |number: &str| text.replacen("\"schema\":1", &format!("\"schema\":{number}"), 1);
    // In the range of the field but not supported.
    rejects_text(&schema("18446744073709551615"), UnsupportedSchema);
    // Anything else makes the document invalid.
    rejects_text(&schema("-1"), OutOfRange);
    rejects_text(&schema("18446744073709551616"), WrongType);
    rejects_text(&schema("1.0"), WrongType);
    let mut document = base();
    document.as_object_mut().expect("object").remove("schema");
    rejects(&document, MissingField);
}

/// Reading stops at the limit: the entry after it has the wrong type and is not looked at.
#[track_caller]
fn stops_in_list(pointer: &str, limit: usize, entry: impl Fn(usize) -> String) {
    let mut list: Vec<Value> = (0..limit).map(|i| json!(entry(i))).collect();
    list.push(json!(1));
    rejects(&with(pointer, Value::Array(list)), TooMany);
}

#[track_caller]
fn stops_in_map(pointer: &str, limit: usize, value: &Value) {
    let mut map = keyed(limit, value, |i| format!("k{i}"));
    map["zzz"] = json!(1);
    rejects(&with(pointer, map), TooMany);
}

#[test]
fn reading_stops_at_64_tags() {
    for list in ["strengths", "weaknesses"] {
        stops_in_list(&format!("/models/m/{list}"), 64, |_| "t".into());
    }
}

#[test]
fn reading_stops_at_40_terms() {
    stops_in_list("/categories/own/terms", 40, |i| format!("term{i}"));
}

#[test]
fn reading_stops_at_200_models_of_a_profile() {
    stops_in_list("/profiles/p/models", 200, |i| format!("m{i}"));
}

#[test]
fn reading_stops_at_100_profiles() {
    stops_in_map("/profiles", 100, &base()["profiles"]["p"]);
}

#[test]
fn reading_stops_at_10000_clients() {
    stops_in_map("/clients", 10_000, &json!("p"));
}

#[test]
fn reading_stops_at_20000_models() {
    let empty = json!({"strengths": [], "weaknesses": [], "benchmarks": {}});
    stops_in_map("/models", 20_000, &empty);
}

#[test]
fn reading_stops_at_57_categories() {
    stops_in_map("/categories", 57, &json!({}));
}

#[test]
fn reading_stops_at_57_benchmarks_of_a_model() {
    let result = base()["models"]["m"]["benchmarks"]["coding"].clone();
    stops_in_map("/models/m/benchmarks", 57, &result);
}

#[test]
fn keys_of_any_object() {
    let later = |count| {
        let mut document = base();
        document["later"] = json!([{"deep": keyed(count, &json!(0), |i| format!("k{i}"))}]);
        document
    };
    accepts(&later(20_000));
    rejects(&later(20_001), TooMany);
}

#[test]
fn terms_begin_with_a_letter_or_digit_and_end_without_space() {
    let terms = |list: Value| with("/categories/own/terms", list);
    for bad in [
        "   ",
        "\u{a0}\u{a0}\u{a0}",
        "\u{200b}\u{200b}\u{200b}",
        "...",
        " abc",
        "abc ",
        "abc\u{a0}",
        "-abc",
    ] {
        assert_eq!(
            kind(load(&terms(json!([bad])))),
            Some(InvalidValue),
            "{bad:?}"
        );
    }
    accepts(&terms(json!(["1st", "éte", "tax return", "abc..."])));
}

#[test]
fn terms_that_are_equal_after_folding() {
    let terms = |list: Value| with("/categories/own/terms", list);
    rejects(&terms(json!(["abc", "abc"])), Duplicate);
    rejects(&terms(json!(["ABC", "abc"])), Duplicate);
    rejects(&terms(json!(["münchen", "Muenchen"])), Duplicate);
    // Each category has its own list.
    let mut document = terms(json!(["abc"]));
    document["categories"]["other"] = json!({"terms": ["abc"]});
    accepts(&document);
}

/// The terms of the table in benchmark-v2 D10.
#[test]
fn the_terms_of_the_design_table_load() {
    let mut document = base();
    document["categories"] = json!({
        "coding": {},
        "tax-letters": {"terms": ["steuer", "einspruch", "tax return"]},
        "law": {"terms": ["einspruch", "steuer"]},
        "homes": {"terms": ["muenchen", "wohnung"]}
    });
    accepts(&document);
}

#[test]
fn negative_zero_becomes_zero() {
    let text = base().to_string().replacen(
        "\"margin\":0.5,\"results\":5,\"score\":0.5",
        "\"margin\":-0.0,\"results\":5,\"score\":-0",
        1,
    );
    let snapshot = Snapshot::from_bytes(text.as_bytes()).expect("zero");
    let result = snapshot.document().models["m"]
        .benchmark("coding")
        .expect("coding");
    for value in [result.score, result.margin] {
        assert!(value == 0.0 && value.is_sign_positive(), "{value}");
    }
}

/// `Probe::<T>::IS` is the inherent constant when `T` can be deserialized, else the one of the trait.
struct Probe<T>(PhantomData<T>);

trait NotDeserialize {
    const IS: bool = false;
}

impl<T> NotDeserialize for Probe<T> {}

#[allow(dead_code, reason = "read through Probe::<T>::IS")]
impl<T: DeserializeOwned> Probe<T> {
    const IS: bool = true;
}

#[test]
fn only_from_bytes_reads_outside_data() {
    let readable = [
        Probe::<String>::IS,
        Probe::<Document>::IS,
        Probe::<Profile>::IS,
        Probe::<Model>::IS,
        Probe::<BenchmarkResult>::IS,
        Probe::<CategoryEntry>::IS,
        Probe::<Timestamp>::IS,
        Probe::<Snapshot>::IS,
    ];
    assert_eq!(
        readable,
        [true, false, false, false, false, false, false, false]
    );
}

#[test]
fn categories() {
    let own = |count: usize, built_in: bool| {
        let mut categories = keyed(count, &json!({}), |i| format!("own-{i}"));
        if built_in {
            for name in [
                "coding",
                "coding-security",
                "creative-writing",
                "factual-qa",
                "instruction-following",
                "reasoning",
                "summarization",
            ] {
                categories[name] = json!({});
            }
        }
        categories["coding"] = json!({});
        with("/categories", categories)
    };
    // 7 built-in and 50 own.
    accepts(&own(50, true));
    rejects(&own(51, true), TooMany);
    // 50 own and one built-in.
    accepts(&own(50, false));
    rejects(&own(51, false), TooMany);

    let named = |name: &str| {
        let mut document = base();
        document["categories"][name] = json!({});
        document
    };
    for good in ["0", "a_b-9", &"a".repeat(40)] {
        accepts(&named(good));
    }
    for bad in [
        "",
        "general",
        "-a",
        "_a",
        "A",
        "a b",
        "a.b",
        "ä",
        &"a".repeat(41),
    ] {
        rejects(&named(bad), InvalidName);
    }
}

#[test]
fn terms() {
    let terms = |list: Value| with("/categories/own/terms", list);
    let many = |count: usize| json!((0..count).map(|i| format!("term{i}")).collect::<Vec<_>>());
    accepts(&terms(json!([])));
    accepts(&terms(many(40)));
    rejects(&terms(many(41)), TooMany);

    // Characters are counted after folding (benchmark-v2 D10): `ö` is two.
    accepts(&terms(json!(["abc"])));
    accepts(&terms(json!(["öl"])));
    accepts(&terms(json!(["a".repeat(64), "ä".repeat(32)])));
    rejects(&terms(json!(["ab"])), TooShort);
    rejects(&terms(json!(["a".repeat(65)])), TooLong);
    rejects(&terms(json!([format!("a{}", "ä".repeat(32))])), TooLong);
    for bad in ["ab\nc", "abc\u{0}", "abc\u{9f}"] {
        rejects(&terms(json!([bad])), InvalidValue);
    }

    for list in [json!([]), json!(["abc"])] {
        let mut document = base();
        document["categories"]["coding"]["terms"] = list;
        rejects(&document, TermsOnBuiltIn);
    }
}

#[test]
fn benchmarks_only_for_listed_categories() {
    let result = base()["models"]["m"]["benchmarks"]["coding"].clone();
    let mut document = base();
    document["models"]["m"]["benchmarks"]["reasoning"] = result;
    rejects(&document, UnknownReference);
}

#[test]
fn tags() {
    for list in ["strengths", "weaknesses"] {
        let tags = |value: Value| with(&format!("/models/m/{list}"), value);
        accepts(&tags(json!(vec!["t"; 64])));
        rejects(&tags(json!(vec!["t"; 65])), TooMany);
        accepts(&tags(json!(["ü".repeat(64), ""])));
        rejects(&tags(json!(["ü".repeat(65)])), TooLong);
    }
}

#[test]
fn a_term_is_not_found_across_two_tags() {
    let mut document = base();
    document["models"]["m"]["strengths"] = json!(["Source CO", "de Review", "", "ÄRGER"]);
    document["models"]["m"]["weaknesses"] = json!([]);
    let snapshot = load(&document).expect("tags");
    let model = &snapshot.document().models["m"];
    for found in ["source co", "de review", "review", "ärger"] {
        assert!(model.strength_contains(found), "{found}");
        assert!(!model.weakness_contains(found), "{found}");
    }
    for across in ["code", "co\nde", "review\n", "reviewärger", ""] {
        assert!(!model.strength_contains(across), "{across:?}");
    }
}

#[test]
fn errors_hold_no_value_of_the_document() {
    const MARKER: &str = "ZQXMARKER";
    let mut stray = base();
    stray["models"][MARKER] = model();
    let mut repeated = base().to_string();
    repeated.insert_str(1, &format!("\"{MARKER}\":1,\"{MARKER}\":1,"));
    let documents = [
        repeated,
        stray.to_string(),
        with("/schema", json!(MARKER)).to_string(),
        with("/clients", json!(MARKER)).to_string(),
        with("/clients/c", json!(MARKER)).to_string(),
        with("/profiles/p/default_model", json!(MARKER)).to_string(),
        with("/models/m/benchmarks/coding/results", json!(MARKER)).to_string(),
        with("/models/m/benchmarks/coding/last_run_at", json!(MARKER)).to_string(),
        format!("{} {MARKER}", base()),
    ];
    for text in documents {
        let error = Snapshot::from_bytes(text.as_bytes()).expect_err("invalid");
        for shown in [error.to_string(), format!("{error:?}")] {
            assert!(!shown.contains(MARKER), "{shown}");
        }
    }
}

#[test]
fn errors_name_kind_and_place() {
    let error = Snapshot::from_bytes(b"{\"schema\":1,\n\"schema\":1}").expect_err("invalid");
    assert!(matches!(error.place, Place::Position { line: 2, .. }));
    assert!(
        error
            .to_string()
            .starts_with("repeated key at line 2 column ")
    );
    let error = load(&with("/clients/c", json!("other"))).expect_err("invalid");
    assert_eq!(error.place, Place::Field("clients[]"));
    assert_eq!(error.to_string(), "unknown reference at clients[]");
}

#[test]
fn debug_output_shows_counts_only() {
    let snapshot = load(&base()).expect("base");
    assert_eq!(
        format!("{snapshot:?}"),
        "Snapshot(schema 1, 1 profiles, 1 clients, 1 models, 2 categories)"
    );
}

/// A xorshift generator with a fixed seed, so that a failure can be repeated.
struct Random(u64);

impl Random {
    fn below(&mut self, bound: usize) -> usize {
        self.0 ^= self.0 << 13;
        self.0 ^= self.0 >> 7;
        self.0 ^= self.0 << 17;
        usize::try_from(self.0 % bound.max(1) as u64).expect("small")
    }
}

/// Random bytes and mutations of the contract file: always a snapshot or an error, never a panic.
#[test]
fn any_bytes() {
    const PIECES: &[u8] = b"{}[]\",:\\0123456789.-+eEaZtnu \n";
    let contract = testdata("contract/snapshot-v1.json");
    let mut random = Random(0x5eed_0bad_cafe_f00d);
    let mut loaded = 0_u32;
    for case in 0..100_000 {
        let mut input = contract.clone();
        if case % 4 == 0 {
            input = (0..random.below(200))
                .map(|_| u8::try_from(random.below(256)).expect("byte"))
                .collect();
        } else {
            for _ in 0..=random.below(4) {
                let at = random.below(input.len());
                let piece = PIECES[random.below(PIECES.len())];
                match random.below(4) {
                    0 => input[at] = piece,
                    1 => input.insert(at, piece),
                    2 => {
                        input.remove(at);
                    }
                    _ => {
                        let end = at + random.below(input.len() - at);
                        let copy = input[at..end].to_vec();
                        input.splice(at..at, copy);
                    }
                }
            }
        }
        loaded += u32::from(Snapshot::from_bytes(&input).is_ok());
    }
    assert!(loaded > 0);
}

/// D14: no text is longer than 1024 bytes after decoding, also where it is ignored.
#[test]
fn texts_of_any_place() {
    let later = |value: Value| {
        let mut document = base();
        document["later"] = json!([{"deep": value}]);
        document
    };
    let longest = "é".repeat(512);
    let longer = format!("{longest}a");
    accepts(&later(json!(longest)));
    accepts(&later(keyed(1, &json!(0), |_| longest.clone())));
    rejects(&later(json!(longer)), TooLong);
    rejects(&later(keyed(1, &json!(0), |_| longer.clone())), TooLong);
    // Counted after decoding: 1024 escapes are 6144 bytes in the document and 1024 afterwards.
    let text = base().to_string();
    let escaped = |count| format!("{{\"later\":\"{}\",{}", "\\u007f".repeat(count), &text[1..]);
    assert_eq!(kind(Snapshot::from_bytes(escaped(1024).as_bytes())), None);
    rejects_text(&escaped(1025), TooLong);
    // Where another type is expected, the text is not handed to an error message.
    for pointer in ["/schema", "/profiles/p/models"] {
        rejects(&with(pointer, json!("\u{7f}".repeat(2000))), TooLong);
    }
}

#[test]
fn tags_are_lower_cased_character_by_character() {
    let document = with("/models/m/strengths", json!(["ΟΔΟΣ"]));
    let snapshot = load(&document).expect("tags");
    assert!(snapshot.document().models["m"].strength_contains("οδοσ"));
}

#[test]
fn results_of_a_model_by_category_and_in_name_order() {
    let result = base()["models"]["m"]["benchmarks"]["coding"].to_string();
    let names = ["summarization", "coding", "reasoning"];
    let mut document = base();
    for name in names {
        document["categories"][name] = json!({});
    }
    document["models"]["m"]["benchmarks"] = json!("RESULTS");
    // Written by hand: a value tree would sort the names before the router sees them.
    let results = names.map(|name| format!("\"{name}\":{result}")).join(",");
    let text = document
        .to_string()
        .replace("\"RESULTS\"", &format!("{{{results}}}"));
    let snapshot = Snapshot::from_bytes(text.as_bytes()).expect("unordered");
    let model = &snapshot.document().models["m"];
    let order: Vec<&str> = model.benchmarks().map(|(name, _)| name).collect();
    assert_eq!(order, ["coding", "reasoning", "summarization"]);
    for name in names {
        assert!(model.benchmark(name).is_some(), "{name}");
    }
    for absent in ["", "a", "factual-qa", "zzz"] {
        assert!(model.benchmark(absent).is_none(), "{absent}");
    }
}
