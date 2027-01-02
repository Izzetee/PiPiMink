//! Candidates, evidence, rank and reason (design D6 of router-decision-api).
#![allow(
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing,
    reason = "test helpers"
)]

use pipimink_router_core::classify::{Category, Classifier, Detected, detect_category};
use pipimink_router_core::score::{Candidate, Decision, Level, decide, rank};
use pipimink_router_core::snapshot::{Snapshot, Timestamp};
use serde_json::{Map, Value, json};

const NOW: &str = "2027-01-02T12:00:00Z";
/// Exactly 180 days before `NOW`, and one second more.
const DAYS_180: &str = "2026-07-06T12:00:00Z";
const DAYS_180_AND_1S: &str = "2026-07-06T11:59:59Z";
const DAYS_10: &str = "2026-12-23T12:00:00Z";
const DAYS_200: &str = "2026-06-16T12:00:00Z";
const FUTURE: &str = "2030-01-01T00:00:00Z";

const BUILT_IN: [&str; 7] = [
    "coding",
    "coding-security",
    "creative-writing",
    "factual-qa",
    "instruction-following",
    "reasoning",
    "summarization",
];

fn now() -> Timestamp {
    Timestamp::parse(NOW).expect("time")
}

/// The evidence of one category: 5 results, margin 0.04, 1000 ms, measured 10 days ago.
fn result(score: f64) -> Value {
    json!({"score": score, "margin": 0.04, "results": 5, "latency_ms": 1000, "last_run_at": DAYS_10})
}

fn with(mut value: Value, field: &str, to: Value) -> Value {
    value[field] = to;
    value
}

fn model(benchmarks: &[(&str, Value)]) -> Value {
    let benchmarks: Map<String, Value> = benchmarks
        .iter()
        .map(|(c, r)| ((*c).to_owned(), r.clone()))
        .collect();
    json!({"strengths": [], "weaknesses": [], "benchmarks": benchmarks})
}

fn coding(result: Value) -> Value {
    model(&[("coding", result)])
}

/// The same result in `n` categories other than `coding`.
fn others(n: usize, result: &Value) -> Vec<(&'static str, Value)> {
    BUILT_IN
        .iter()
        .filter(|c| **c != "coding")
        .take(n)
        .map(|c| (*c, result.clone()))
        .collect()
}

fn strong(model: Value) -> Value {
    with(model, "strengths", json!(["code-generation"]))
}

fn weak(model: Value) -> Value {
    with(model, "weaknesses", json!(["code-generation"]))
}

/// One profile over the listed names; the first one is the default.
fn build(categories: &[&str], listed: &[&str], models: &[(&str, Value)]) -> Snapshot {
    let object = |entries: Vec<(String, Value)>| Value::Object(entries.into_iter().collect());
    let document = json!({
        "schema": 1,
        "default_profile": "",
        "profiles": {"p": {"models": listed, "default_model": listed[0], "reasoning_effort": ""}},
        "clients": {},
        "models": object(models.iter().map(|(n, m)| ((*n).to_owned(), m.clone())).collect()),
        "categories": object(categories.iter().map(|c| {
            let entry = if BUILT_IN.contains(c) { json!({}) } else { json!({"terms": ["steuer", "einspruch"]}) };
            ((*c).to_owned(), entry)
        }).collect()),
    });
    Snapshot::from_bytes(&serde_json::to_vec(&document).expect("test JSON"))
        .unwrap_or_else(|e| panic!("test snapshot: {:?} {:?}", e.kind, e.place))
}

fn snapshot(models: &[(&str, Value)]) -> Snapshot {
    let names: Vec<&str> = models.iter().map(|m| m.0).collect();
    build(&BUILT_IN, &names, models)
}

const CODING: Detected<'static> = Detected::Classified(Category::Coding);
const GENERAL: Detected<'static> = Detected::Classified(Category::General);

fn decided_in<'a>(snapshot: &'a Snapshot, category: Detected<'_>) -> Decision<'a> {
    decide(
        category,
        &snapshot.document().profiles["p"],
        snapshot,
        now(),
    )
}

fn ranked<'a>(snapshot: &'a Snapshot, category: Detected<'_>) -> Vec<Candidate<'a>> {
    rank(
        category,
        &snapshot.document().profiles["p"],
        snapshot,
        now(),
    )
}

fn names<'a>(snapshot: &'a Snapshot, category: Detected<'_>) -> Vec<&'a str> {
    ranked(snapshot, category).iter().map(|c| c.model).collect()
}

/// The winner and its reason of a scored decision.
fn scored<'a>(snapshot: &'a Snapshot, category: Detected<'_>) -> (&'a str, String) {
    match decided_in(snapshot, category) {
        Decision::Scored { model, reason } => (model, reason),
        other => panic!("not scored: {other:?}"),
    }
}

fn field<'a>(reason: &'a str, name: &str) -> &'a str {
    reason
        .split(' ')
        .find_map(|part| part.strip_prefix(name)?.strip_prefix('='))
        .unwrap_or_else(|| panic!("no {name} in {reason}"))
}

#[track_caller]
fn assert_wins(category: Detected<'_>, a: Value, b: Value, winner: &str, decided: &str) {
    let snapshot = snapshot(&[("m-a", a), ("m-b", b)]);
    let (model, reason) = scored(&snapshot, category);
    assert_eq!(
        (model, field(&reason, "decided")),
        (winner, decided),
        "{reason}"
    );
    assert_eq!(names(&snapshot, category)[0], winner);
}

#[track_caller]
fn assert_default(category: Detected<'_>, a: Value, b: Value) {
    let snapshot = snapshot(&[("m-a", a), ("m-b", b)]);
    assert_eq!(
        decided_in(&snapshot, category),
        Decision::NoEvidence {
            model: "m-a",
            reason: "default=no_evidence".to_owned()
        }
    );
}

#[test]
fn table_of_d6() {
    let margin = |score, h| with(result(score), "margin", json!(h));
    let ms = |result, l: Value| with(result, "latency_ms", l);
    let at = |result, t: &str| with(result, "last_run_at", json!(t));
    let four = |score| model(&others(4, &result(score)));

    // measured beats measured
    assert_wins(
        CODING,
        coding(result(0.9)),
        coding(result(0.6)),
        "m-a",
        "benchmark",
    );
    // unmeasured with best tags
    assert_wins(
        CODING,
        coding(result(0.4)),
        strong(model(&[])),
        "m-a",
        "evidence",
    );
    // unmeasured with good other categories
    assert_wins(CODING, coding(result(0.4)), four(0.95), "m-a", "evidence");
    // single lucky result
    let lucky = with(result(1.0), "results", json!(1));
    assert_wins(
        CODING,
        coding(result(0.6)),
        coding(lucky),
        "m-a",
        "evidence",
    );
    // both only `overall`
    assert_wins(CODING, four(0.7), four(0.8), "m-b", "benchmark");
    // `general`, one with fewer categories
    let mut seven = others(4, &result(0.9));
    seven.extend(
        BUILT_IN
            .iter()
            .filter(|c| !seven.iter().any(|s| s.0 == **c))
            .map(|c| (*c, result(0.4)))
            .collect::<Vec<_>>(),
    );
    assert_eq!(seven.len(), 7);
    assert_wins(GENERAL, four(0.9), model(&seven), "m-b", "benchmark");
    // old result discounted
    assert_wins(
        CODING,
        coding(at(margin(0.80, 0.01), DAYS_200)),
        coding(margin(0.75, 0.01)),
        "m-b",
        "benchmark",
    );
    // old but clearly better
    assert_wins(
        CODING,
        coding(at(result(0.95), DAYS_200)),
        coding(result(0.60)),
        "m-a",
        "benchmark",
    );
    // old, then measured again
    assert_wins(
        CODING,
        coding(margin(0.80, 0.01)),
        coding(margin(0.75, 0.01)),
        "m-a",
        "benchmark",
    );
    // equal, one faster
    assert_wins(
        CODING,
        coding(ms(result(0.80), json!(1500))),
        coding(ms(margin(0.77, 0.03), json!(600))),
        "m-b",
        "latency",
    );
    // equal, same speed
    assert_wins(
        CODING,
        coding(result(0.80)),
        strong(coding(ms(result(0.77), json!(1100)))),
        "m-b",
        "tags",
    );
    // equal, latency unknown
    assert_wins(
        CODING,
        coding(ms(result(0.80), json!(null))),
        coding(ms(result(0.78), json!(900))),
        "m-b",
        "latency",
    );
    // cap of the interval
    assert_wins(
        CODING,
        coding(margin(0.90, 0.43)),
        coding(ms(margin(0.75, 0.02), json!(100))),
        "m-a",
        "benchmark",
    );
    // weakness tag
    assert_wins(
        CODING,
        weak(coding(result(0.7))),
        coding(result(0.7)),
        "m-b",
        "tags",
    );
    // tags against benchmark
    assert_wins(
        CODING,
        weak(coding(result(0.9))),
        strong(coding(result(0.6))),
        "m-a",
        "benchmark",
    );
    // nobody measured
    assert_default(CODING, model(&[]), model(&[]));
    // `general`, overall
    let a: Vec<_> = others(4, &result(0.0))
        .into_iter()
        .zip([0.8, 0.7, 0.6, 0.5])
        .map(|((c, _), score)| (c, result(score)))
        .collect();
    assert_wins(
        GENERAL,
        model(&a),
        model(&others(3, &result(0.99))),
        "m-a",
        "evidence",
    );
    // `general`, nobody
    assert_default(GENERAL, model(&others(3, &result(0.99))), model(&[]));
    // equal in everything
    assert_wins(
        CODING,
        coding(result(0.7)),
        coding(result(0.7)),
        "m-a",
        "name",
    );
}

/// Every order of three names.
const ORDERS: [[&str; 3]; 6] = [
    ["m-a", "m-b", "m-c"],
    ["m-a", "m-c", "m-b"],
    ["m-b", "m-a", "m-c"],
    ["m-b", "m-c", "m-a"],
    ["m-c", "m-a", "m-b"],
    ["m-c", "m-b", "m-a"],
];

#[track_caller]
fn assert_chain(models: [Value; 3], expected: [&str; 3]) -> String {
    let models: Vec<_> = ["m-a", "m-b", "m-c"].into_iter().zip(models).collect();
    let mut reasons = Vec::new();
    for order in ORDERS {
        let snapshot = build(&BUILT_IN, &order, &models);
        assert_eq!(names(&snapshot, CODING), expected, "{order:?}");
        let (model, reason) = scored(&snapshot, CODING);
        assert_eq!(model, expected[0], "{order:?}");
        reasons.push(reason);
    }
    reasons.dedup();
    assert_eq!(reasons.len(), 1);
    reasons.remove(0)
}

#[test]
fn chains_of_d6() {
    let chain = |score, h: f64, ms: u32| {
        coding(with(
            with(result(score), "margin", json!(h)),
            "latency_ms",
            json!(ms),
        ))
    };
    assert_chain(
        [
            chain(0.80, 0.04, 1500),
            chain(0.76, 0.04, 1000),
            chain(0.72, 0.04, 500),
        ],
        ["m-b", "m-a", "m-c"],
    );
    assert_chain(
        [
            chain(0.7 - 1.6e-9, 0.0, 1000),
            chain(0.7 - 0.8e-9, 0.0, 1000),
            chain(0.7, 0.0, 1000),
        ],
        ["m-b", "m-c", "m-a"],
    );
    assert_chain(
        [
            chain(0.80, 0.09, 1500),
            chain(0.76, 0.01, 1000),
            strong(chain(0.71, 0.01, 1000)),
        ],
        ["m-b", "m-c", "m-a"],
    );
    let reason = assert_chain(
        [
            chain(0.76, 0.01, 1000),
            chain(0.80, 0.09, 1000),
            strong(chain(0.71, 0.01, 1000)),
        ],
        ["m-a", "m-c", "m-b"],
    );
    assert_eq!(field(&reason, "decided"), "benchmark");
}

#[test]
fn age_of_180_days() {
    let aged = |at: &str| {
        let s = snapshot(&[("m", coding(with(result(0.8), "last_run_at", json!(at))))]);
        let c = ranked(&s, CODING)[0];
        (c.score, c.margin)
    };
    assert_eq!(aged(DAYS_180), (0.8, 0.04));
    assert_eq!(aged(DAYS_180_AND_1S), (0.8 * 0.9, 0.04 * 0.9));
    assert_eq!(aged(FUTURE), (0.8, 0.04));
}

#[test]
fn a_category_is_measured_from_two_results() {
    let level = |results: u32| {
        let s = snapshot(&[("m", coding(with(result(0.8), "results", json!(results))))]);
        ranked(&s, CODING)[0].level
    };
    assert_eq!(level(0), Level::None);
    assert_eq!(level(1), Level::None);
    assert_eq!(level(2), Level::Category);
}

#[test]
fn overall_needs_more_than_half_of_the_active_categories() {
    let active = ["a", "b", "c", "d", "e", "f", "g", "h"];
    for n in [1, 2, 7, 8] {
        let categories: Vec<&str> = active[..n].to_vec();
        for measured in 0..=n {
            let benchmarks: Vec<_> = categories[..measured]
                .iter()
                .map(|c| (*c, result(0.8)))
                .collect();
            let s = build(&categories, &["m"], &[("m", model(&benchmarks))]);
            let candidate = ranked(&s, GENERAL)[0];
            let expected = if measured > n / 2 {
                Level::Overall
            } else {
                Level::None
            };
            assert_eq!(candidate.level, expected, "{measured} of {n}");
            if expected == Level::Overall {
                let score = 0.8 * measured as f64 / n as f64;
                let margin = 0.04 * (measured as f64).sqrt() / n as f64;
                assert!((candidate.score - score).abs() < 1e-12);
                assert!((candidate.margin - margin).abs() < 1e-12);
            }
        }
    }
    // No active category at all.
    let s = build(&[], &["m"], &[("m", model(&[]))]);
    assert_eq!(ranked(&s, CODING)[0].level, Level::None);
}

#[test]
fn overall_evidence_discounts_old_results_with_their_margin() {
    let mut benchmarks = others(3, &result(0.8));
    benchmarks.push((
        "summarization",
        with(result(0.8), "last_run_at", json!(DAYS_200)),
    ));
    let s = snapshot(&[("m", model(&benchmarks))]);
    let c = ranked(&s, CODING)[0];
    assert!((c.score - (3.0 * 0.8 + 0.72) / 7.0).abs() < 1e-12);
    assert!((c.margin - (3.0 * 0.04_f64.powi(2) + 0.036_f64.powi(2)).sqrt() / 7.0).abs() < 1e-12);
}

#[test]
fn latency_within_1_2_times_the_fastest() {
    for (fast, slow, winner) in [
        (1000, 1200, "m-a"),
        (1000, 1201, "m-b"),
        (5, 6, "m-a"),
        (5, 7, "m-b"),
        (3_579_139_413, u32::MAX, "m-a"),
        (3_579_139_412, u32::MAX, "m-b"),
    ] {
        let ms = |l: u32| coding(with(result(0.8), "latency_ms", json!(l)));
        // `m-a` wins by name unless it is too slow.
        let s = snapshot(&[("m-a", ms(slow)), ("m-b", ms(fast))]);
        assert_eq!(scored(&s, CODING).0, winner, "{fast} {slow}");
    }
}

#[test]
fn overall_latency_is_the_mean_over_all_active_categories() {
    let all = |ms: [u32; 7]| {
        let benchmarks: Vec<_> = BUILT_IN
            .iter()
            .zip(ms)
            .map(|(c, l)| (*c, with(result(0.8), "latency_ms", json!(l))))
            .collect();
        model(&benchmarks)
    };
    let s = snapshot(&[
        ("m-a", all([1200, 1200, 1200, 1200, 1200, 1200, 1201])),
        ("m-b", all([1000; 7])),
    ]);
    let (winner, reason) = scored(&s, GENERAL);
    assert_eq!((winner, field(&reason, "decided")), ("m-b", "latency"));
    let s = snapshot(&[("m-a", all([1200; 7])), ("m-b", all([1000; 7]))]);
    assert_eq!(scored(&s, GENERAL).0, "m-a");
    // The mean is rounded to whole milliseconds, half up.
    let two = build(
        &["coding", "reasoning"],
        &["m"],
        &[(
            "m",
            model(&[
                ("coding", with(result(0.8), "latency_ms", json!(10))),
                ("reasoning", with(result(0.8), "latency_ms", json!(11))),
            ]),
        )],
    );
    assert_eq!(field(&scored(&two, GENERAL).1, "ms"), "11");
    assert_eq!(ranked(&two, GENERAL)[0].latency_ms, Some(11));
    let s = snapshot(&[("m", all([10, 10, 10, 11, 11, 11, 11]))]);
    assert_eq!(field(&scored(&s, GENERAL).1, "ms"), "11");
    // Not every category measured: unknown.
    let s = snapshot(&[("m", model(&others(4, &result(0.8))))]);
    assert_eq!(field(&scored(&s, GENERAL).1, "ms"), "none");
    assert_eq!(ranked(&s, GENERAL)[0].latency_ms, None);
    // One latency unknown: unknown.
    let mut benchmarks: Vec<_> = BUILT_IN.iter().map(|c| (*c, result(0.8))).collect();
    benchmarks[6].1["latency_ms"] = json!(null);
    let s = snapshot(&[("m", model(&benchmarks))]);
    assert_eq!(ranked(&s, GENERAL)[0].latency_ms, None);
}

#[test]
fn equal_up_to_the_cap_of_0_10() {
    let first = |a: f64, b: f64| {
        let wide = |score| coding(with(result(score), "margin", json!(0.5)));
        let s = snapshot(&[("m-a", wide(a)), ("m-b", wide(b))]);
        scored(&s, CODING).0.to_owned()
    };
    assert_eq!(first(0.7, 0.8), "m-a");
    assert_eq!(first(0.7, 0.800_001), "m-b");
}

#[test]
fn tolerance_of_1e_9() {
    let first = |difference: f64| {
        let exact = |score| coding(with(result(score), "margin", json!(0.0)));
        let s = snapshot(&[("m-a", exact(0.5 - difference)), ("m-b", exact(0.5))]);
        scored(&s, CODING).0.to_owned()
    };
    assert_eq!(first(0.9e-9), "m-a");
    assert_eq!(first(1.1e-9), "m-b");
}

#[test]
fn tags_by_category() {
    for (category, term) in [
        ("coding", "code"),
        ("coding", "coding"),
        ("coding", "programming"),
        ("coding", "debug"),
        ("coding", "software"),
        ("coding-security", "security"),
        ("coding-security", "secure"),
        ("coding-security", "vulnerab"),
        ("reasoning", "reason"),
        ("reasoning", "logic"),
        ("reasoning", "math"),
        ("reasoning", "analytic"),
        ("summarization", "summar"),
        ("summarization", "condens"),
        ("instruction-following", "instruction"),
        ("instruction-following", "format"),
        ("instruction-following", "structured"),
        ("creative-writing", "creative"),
        ("creative-writing", "story"),
        ("creative-writing", "poetry"),
        ("creative-writing", "fiction"),
        ("creative-writing", "narrative"),
        ("factual-qa", "fact"),
        ("factual-qa", "knowledge"),
        ("factual-qa", "trivia"),
        ("factual-qa", "question-answer"),
    ] {
        let classified = classified(category);
        let tagged = |list: &str| {
            let tag = format!("Very-{}x", term.to_uppercase());
            with(model(&[(category, result(0.8))]), list, json!([tag]))
        };
        let plain = model(&[(category, result(0.8))]);
        let s = snapshot(&[("m-a", plain.clone()), ("m-b", tagged("strengths"))]);
        assert_eq!(names(&s, classified), ["m-b", "m-a"], "{term}");
        let s = snapshot(&[("m-a", tagged("weaknesses")), ("m-b", plain)]);
        assert_eq!(names(&s, classified), ["m-b", "m-a"], "{term}");
        // A strength and a weakness: the strength counts.
        let both = with(tagged("weaknesses"), "strengths", json!([term]));
        let s = snapshot(&[("m-a", model(&[(category, result(0.8))])), ("m-b", both)]);
        assert_eq!(names(&s, classified), ["m-b", "m-a"], "{term}");
    }
}

fn classified(name: &str) -> Detected<'static> {
    let category = [
        Category::CodingSecurity,
        Category::Coding,
        Category::Reasoning,
        Category::Summarization,
        Category::InstructionFollowing,
        Category::CreativeWriting,
        Category::FactualQa,
        Category::General,
    ]
    .into_iter()
    .find(|c| c.as_str() == name)
    .expect("category");
    Detected::Classified(category)
}

struct Never;

impl Classifier for Never {
    fn classify(&self, _: &str) -> Category {
        Category::General
    }
}

#[test]
fn own_category_and_general_ignore_tags() {
    let tags = json!(["tax-office", "general"]);
    let plain = model(&[("tax-office", result(0.8))]);
    let tagged = with(plain.clone(), "strengths", tags.clone());
    let s = build(
        &["tax-office"],
        &["m-a", "m-b"],
        &[("m-a", plain.clone()), ("m-b", tagged)],
    );
    let own = detect_category("Einspruch zur Steuer", &s, &Never);
    assert_eq!(own.as_str(), "tax-office");
    assert_eq!(names(&s, own), ["m-a", "m-b"]);
    assert_eq!(names(&s, GENERAL), ["m-a", "m-b"]);
}

#[test]
fn candidates_are_the_available_models_of_the_profile() {
    let s = build(
        &BUILT_IN,
        &["gone", "m-b", "m-a"],
        &[("m-a", coding(result(0.5))), ("m-b", coding(result(0.9)))],
    );
    assert_eq!(names(&s, CODING), ["m-b", "m-a"]);
    assert_eq!(field(&scored(&s, CODING).1, "candidates"), "2");
    let s = build(&BUILT_IN, &["gone", "m-a"], &[("m-a", coding(result(0.5)))]);
    assert_eq!(field(&scored(&s, CODING).1, "decided"), "only");
}

#[test]
fn a_default_model_that_is_not_available_is_never_named() {
    // The first listed model is the default.
    let s = build(&BUILT_IN, &["gone", "m-a"], &[("m-a", model(&[]))]);
    assert_eq!(decided_in(&s, CODING), Decision::NoSafeDefault);
    let s = build(&BUILT_IN, &["gone"], &[]);
    assert_eq!(decided_in(&s, CODING), Decision::NoSafeDefault);
    // With evidence of another model the decision is scored.
    let s = build(&BUILT_IN, &["gone", "m-a"], &[("m-a", coding(result(0.5)))]);
    assert_eq!(scored(&s, CODING).0, "m-a");
}

#[test]
fn reason_form() {
    let s = snapshot(&[
        ("m-a", coding(with(result(0.8), "latency_ms", json!(840)))),
        ("m-b", coding(result(0.5))),
    ]);
    assert_eq!(
        scored(&s, CODING).1,
        "category=coding evidence=category candidates=2 score=0.80 margin=0.04 ms=840 decided=benchmark"
    );
    let s = snapshot(&[("m", model(&others(4, &result(0.7))))]);
    assert_eq!(
        scored(&s, CODING).1,
        "category=coding evidence=overall candidates=1 score=0.40 margin=0.01 ms=none decided=only"
    );
}

#[test]
fn reason_stays_short_with_the_longest_values() {
    let own = "a".repeat(40);
    let best = json!({"score": 1.0, "margin": 1.0, "results": 1_000_000, "latency_ms": u32::MAX,
        "last_run_at": "9999-12-31T23:59:59Z"});
    let names: Vec<String> = (0..200).map(|i| format!("{i:0>200}")).collect();
    let listed: Vec<&str> = names.iter().map(String::as_str).collect();
    let models: Vec<_> = listed
        .iter()
        .map(|n| (*n, model(&[(own.as_str(), best.clone())])))
        .collect();
    let s = build(&[&own], &listed, &models);
    let category = detect_category("Einspruch zur Steuer", &s, &Never);
    assert_eq!(category.as_str(), own);
    let (_, reason) = scored(&s, category);
    assert!(reason.is_ascii() && reason.len() <= 200, "{reason}");
}

#[test]
fn the_same_decision_every_time() {
    let s = snapshot(&[("m-a", coding(result(0.8))), ("m-b", coding(result(0.79)))]);
    let first = decided_in(&s, CODING);
    for _ in 0..100 {
        assert_eq!(decided_in(&s, CODING), first);
    }
}

/// A fixed seed gives the same cases in every run.
struct Random(u64);

impl Random {
    fn below(&mut self, n: u64) -> u64 {
        self.0 ^= self.0 << 13;
        self.0 ^= self.0 >> 7;
        self.0 ^= self.0 << 17;
        self.0 % n
    }

    fn pick<T: Clone>(&mut self, values: &[T]) -> T {
        values[self.below(values.len() as u64) as usize].clone()
    }
}

/// Values close to each other, so that chains, ties and every step of the rank happen often.
fn random_model(random: &mut Random) -> Value {
    let mut benchmarks = Vec::new();
    let coverage = random.below(9);
    for category in BUILT_IN {
        if random.below(8) < coverage {
            let score = 0.5 + 0.02 * random.below(20) as f64;
            benchmarks.push((
                category,
                json!({
                    "score": score,
                    "margin": random.pick(&[0.0, 0.01, 0.03, 0.05, 0.09, 0.4]),
                    "results": random.pick(&[1, 2, 5, 5]),
                    "latency_ms": random.pick(&[None, Some(500), Some(600), Some(700), Some(1500)]),
                    "last_run_at": random.pick(&[DAYS_10, DAYS_10, DAYS_200]),
                }),
            ));
        }
    }
    model(&benchmarks)
}

fn random_tags(random: &mut Random, model: Value) -> Value {
    let tags = [json!([]), json!(["code", "math"]), json!(["story", "fact"])];
    let strengths = random.pick(&tags);
    let weaknesses = random.pick(&tags);
    with(
        with(model, "strengths", strengths),
        "weaknesses",
        weaknesses,
    )
}

fn threshold(x: &Candidate<'_>, y: &Candidate<'_>) -> f64 {
    (x.margin * x.margin + y.margin * y.margin).sqrt().min(0.10) + 1e-9
}

/// The latency of D6 from the snapshot, as the sum of its parts. Within a level every candidate has the same number of
/// parts, so the sums compare like the exact means.
fn latency_sum(snapshot: &Snapshot, category: Detected<'_>, c: &Candidate<'_>) -> Option<u64> {
    let document = snapshot.document();
    let model = &document.models[c.model];
    let ms = |name: &str| model.benchmark(name)?.latency_ms.map(u64::from);
    if c.level == Level::Category {
        return ms(category.as_str());
    }
    document
        .categories
        .keys()
        .map(|name| {
            model.benchmark(name).filter(|r| r.results >= 2)?;
            ms(name)
        })
        .sum()
}

/// What D6 promises of a rank, computed here from the evidence of the candidates.
fn assert_rank_holds(snapshot: &Snapshot, category: Detected<'_>, rank: &[Candidate<'_>]) {
    for (i, winner) in rank.iter().enumerate() {
        let rest = &rank[i..];
        assert!(rest.iter().all(|c| c.level <= winner.level));
        if winner.level == Level::None {
            continue;
        }
        let level: Vec<_> = rest.iter().filter(|c| c.level == winner.level).collect();
        let best = level
            .iter()
            .max_by(|a, b| {
                a.score
                    .total_cmp(&b.score)
                    .then(b.margin.total_cmp(&a.margin))
                    .then(b.model.cmp(a.model))
            })
            .expect("best");
        assert!(best.score - winner.score <= 0.10 + 1e-9);
        let equal: Vec<_> = level
            .iter()
            .filter(|c| best.score - c.score <= threshold(best, c))
            .collect();
        let ms = |c: &Candidate<'_>| latency_sum(snapshot, category, c);
        let fastest = equal.iter().filter_map(|c| ms(c)).min();
        let left = equal.iter().filter(|c| match fastest {
            Some(f) => ms(c).is_some_and(|l| 5 * l <= 6 * f),
            None => true,
        });
        for other in left {
            assert!(
                other.score - winner.score <= threshold(other, winner),
                "{} is clearly better than {}",
                other.model,
                winner.model
            );
        }
    }
}

#[test]
fn properties_of_generated_cases() {
    let mut random = Random(0x5eed_2027);
    for case in 0..500 {
        let count = 1 + random.below(9) as usize;
        let names: Vec<String> = (0..count).map(|i| format!("m{i}")).collect();
        let mut listed: Vec<&str> = names.iter().map(String::as_str).collect();
        let models: Vec<_> = listed
            .iter()
            .map(|n| (*n, random_model(&mut random)))
            .collect();
        let tagged: Vec<_> = models
            .iter()
            .map(|(n, m)| (*n, random_tags(&mut random, m.clone())))
            .collect();
        let category = classified(random.pick(&["coding", "factual-qa", "general"]));
        let plain = build(&BUILT_IN, &listed, &models);
        let with_tags = build(&BUILT_IN, &listed, &tagged);
        for s in [&plain, &with_tags] {
            let order = ranked(s, category);
            let mut all: Vec<_> = order.iter().map(|c| c.model).collect();
            all.sort_unstable();
            assert_eq!(all, names, "every candidate once, case {case}");
            assert_rank_holds(s, category, &order);
            match decided_in(s, category) {
                Decision::Scored { model, reason } => {
                    assert_eq!(model, order[0].model);
                    assert_ne!(order[0].level, Level::None);
                    assert!(reason.len() <= 200 && reason.is_ascii());
                }
                Decision::NoEvidence { model, .. } => {
                    assert_eq!(model, listed[0]);
                    assert_eq!(order[0].level, Level::None);
                }
                Decision::NoSafeDefault => panic!("every listed model is available"),
            }
        }
        let first = ranked(&with_tags, category);
        for i in (1..listed.len()).rev() {
            listed.swap(i, random.below(i as u64 + 1) as usize);
        }
        let shuffled = build(&BUILT_IN, &listed, &tagged);
        assert_eq!(ranked(&shuffled, category), first, "case {case}");
    }
}
