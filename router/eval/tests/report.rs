//! Shares, interval, quality lost, the decision rule and the report (design D17 and D18 of router-decision-api).
//! Every prompt here is synthetic and written for this test. No test reads a file of `router/testdata/` except the
//! fixture `models.json`, and `--final` only runs in throwaway repositories.
#![allow(
    clippy::unwrap_used,
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing,
    reason = "test helpers"
)]

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::sync::atomic::{AtomicU64, Ordering};

use pipimink_router_core::classify::{Category, Detected, KeywordClassifier};
use pipimink_router_core::score::{Decision, decide};
use pipimink_router_core::snapshot::Snapshot;
use pipimink_router_eval::evaluate::{
    Evaluation, LABELS, LANGS, Outcome, Quality, Shares, Tally, evaluate, fixed_test_time,
};
use pipimink_router_eval::prompts::parse_prompts;
use pipimink_router_eval::report::{
    BEGIN, END, Part, decision, render, replace_file, replace_section, write_error,
};
use pipimink_router_eval::rule::{Condition, Latency, Measured, Runtime, Variant, Verdict, apply};
use pipimink_router_eval::stats::{Interval, Paired, interval};
use pipimink_router_eval::{Build, run};
use serde_json::{Value, json};

const FOUR: [&str; 4] = ["coding", "factual-qa", "instruction-following", "reasoning"];
const BUILT_IN: [&str; 7] = [
    "coding",
    "coding-security",
    "creative-writing",
    "factual-qa",
    "instruction-following",
    "reasoning",
    "summarization",
];

// --- helpers -----------------------------------------------------------------------------------------------------

/// A snapshot with the seven built-in categories; each model is (name, [(category, score)]).
fn snapshot(models: &[(&str, &[(&str, f64)])], default: &str, unavailable: &[&str]) -> Snapshot {
    let names: Vec<&str> = models.iter().map(|m| m.0).collect();
    let listed: serde_json::Map<String, Value> = models
        .iter()
        .filter(|m| !unavailable.contains(&m.0))
        .map(|(name, results)| {
            let benchmarks: serde_json::Map<String, Value> = results
                .iter()
                .map(|(category, score)| {
                    let result = json!({"score": score, "margin": 0.01, "results": 5, "latency_ms": 1000,
                        "last_run_at": "2026-12-01T08:00:00Z"});
                    ((*category).to_owned(), result)
                })
                .collect();
            let model = json!({"strengths": [], "weaknesses": [], "benchmarks": benchmarks});
            ((*name).to_owned(), model)
        })
        .collect();
    let categories: serde_json::Map<String, Value> = BUILT_IN
        .iter()
        .map(|c| ((*c).to_owned(), json!({})))
        .collect();
    let document = json!({
        "schema": 1,
        "default_profile": "all",
        "profiles": {"all": {"models": names, "default_model": default, "reasoning_effort": ""}},
        "clients": {},
        "models": listed,
        "categories": categories,
    });
    Snapshot::from_bytes(document.to_string().as_bytes()).expect("snapshot")
}

fn line(lang: &str, category: &str, n: u32, text: &str) -> String {
    json!({"id": format!("{lang}-{category}-{n:02}"), "lang": lang, "category": category, "text": text})
        .to_string()
        // The key order of D18.
        .pipe_reorder()
}

trait Reorder {
    fn pipe_reorder(self) -> String;
}

impl Reorder for String {
    fn pipe_reorder(self) -> String {
        let v: Value = serde_json::from_str(&self).expect("json");
        format!(
            r#"{{"id":{},"lang":{},"category":{},"text":{}}}"#,
            v["id"], v["lang"], v["category"], v["text"]
        )
    }
}

fn run_on(snapshot: &Snapshot, lines: &[String]) -> Evaluation {
    let prompts = parse_prompts(&lines.join("\n")).expect("prompts");
    evaluate(snapshot, &prompts, &KeywordClassifier).expect("evaluation")
}

fn tally(correct: u32, total: u32) -> Tally {
    Tally { correct, total }
}

#[track_caller]
fn close(value: Option<f64>, expected: f64) {
    assert!((value.unwrap() - expected).abs() < 1e-12, "{value:?}");
}

fn label(name: &str) -> usize {
    LABELS
        .iter()
        .position(|c| c.as_str() == name)
        .expect("label")
}

// --- shares and quality lost -------------------------------------------------------------------------------------

#[test]
fn four_prompts_with_hand_computed_shares_and_quality_lost() {
    let snapshot = snapshot(
        &[
            ("m-a", &[("coding", 0.9), ("factual-qa", 0.5)]),
            ("m-b", &[("coding", 0.6), ("factual-qa", 0.8)]),
        ],
        "m-a",
        &[],
    );
    let result = run_on(
        &snapshot,
        &[
            line("en", "coding", 1, "Refactor this function"),
            line("en", "factual-qa", 1, "What is a tide?"),
            // Detected as coding: m-a is chosen, 0.8 - 0.5 is lost.
            line("de", "factual-qa", 1, "Debug this code"),
            // No model has evidence for general: the default answers and the prompt is left out of quality lost.
            line("de", "general", 1, "Guten Morgen"),
        ],
    );
    let shares = result.shares();
    assert_eq!(shares.overall, tally(3, 4));
    assert_eq!(shares.categories[label("coding")], tally(1, 1));
    assert_eq!(shares.categories[label("factual-qa")], tally(1, 2));
    assert_eq!(shares.categories[label("general")], tally(1, 1));
    assert_eq!(shares.categories[label("reasoning")], tally(0, 0));
    assert_eq!(LANGS, ["de", "en"]);
    assert_eq!(shares.languages, [tally(1, 2), tally(2, 2)]);
    let quality = result.quality();
    assert_eq!((quality.counted, quality.left_out), (3, 1));
    close(quality.mean(), 0.1);
    close(quality.p95(), 0.3);
    let wrong: Vec<_> = result
        .outcomes
        .iter()
        .filter(|o| !o.correct)
        .map(|o| (o.id.as_str(), o.detected.as_str()))
        .collect();
    assert_eq!(wrong, [("de-factual-qa-01", "coding")]);
}

#[test]
fn a_default_answer_and_a_missing_safe_default_count_as_their_choice() {
    let models: &[(&str, &[(&str, f64)])] =
        &[("m-a", &[("coding", 0.9)]), ("m-b", &[("coding", 0.6)])];
    // "Hello there" is detected as general, which has no evidence: the default answers.
    let prompt = [line("en", "coding", 1, "Hello there")];
    let default = run_on(&snapshot(models, "m-b", &[]), &prompt);
    close(default.quality().mean(), 0.3);
    // No safe default: there is no answer, so the whole reference is lost.
    let none = run_on(&snapshot(models, "m-b", &["m-b"]), &prompt);
    close(none.quality().mean(), 0.9);
    assert_eq!(none.quality().counted, 1);
}

#[test]
fn a_negative_difference_counts_as_zero() {
    let four: Vec<(&str, f64)> = [
        "factual-qa",
        "reasoning",
        "summarization",
        "creative-writing",
    ]
    .iter()
    .map(|c| (*c, 0.9))
    .collect();
    // For coding m-a is measured (0.3), m-b has only the overall value 0.514, which is higher than the reference.
    let snapshot = snapshot(&[("m-a", &[("coding", 0.3)]), ("m-b", &four)], "m-a", &[]);
    let result = run_on(&snapshot, &[line("en", "coding", 1, "What is a tide?")]);
    assert_eq!(result.quality().mean(), Some(0.0));
    assert_eq!(result.quality().counted, 1);
}

#[test]
fn both_cases_of_the_design() {
    let four: Vec<(&str, f64)> = FOUR[1..]
        .iter()
        .chain(&["summarization"])
        .map(|c| (*c, 0.9))
        .collect();
    let snapshot = snapshot(&[("m-a", &four), ("m-b", &[("coding", 0.8)])], "m-a", &[]);
    // Detected as factual-qa: m-a is chosen and 0.8 - 3.6 / 7 = 0.285714 is lost.
    let m_a = run_on(&snapshot, &[line("en", "coding", 1, "What is a tide?")]);
    close(m_a.quality().mean(), 0.8 - 3.6 / 7.0);
    let m_b = run_on(&snapshot, &[line("en", "coding", 1, "Debug this code")]);
    assert_eq!(m_b.quality().mean(), Some(0.0));
}

#[test]
fn the_categories_of_the_fixture_make_a_difference() {
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("../testdata/eval/models.json");
    let snapshot = Snapshot::from_bytes(&std::fs::read(path).unwrap()).unwrap();
    let profile = &snapshot.document().profiles["all"];
    let winners: std::collections::BTreeSet<&str> = LABELS
        .into_iter()
        .filter(|c| *c != Category::General)
        .map(|category| {
            match decide(
                Detected::Classified(category),
                profile,
                &snapshot,
                fixed_test_time().unwrap(),
            ) {
                Decision::Scored { model, .. } => model,
                _ => panic!("not scored"),
            }
        })
        .collect();
    assert!(winners.len() >= 3, "{winners:?}");
}

#[test]
fn a_prompt_line_that_does_not_fit_names_the_line_and_no_text() {
    let good = line("en", "coding", 1, "MARKER");
    for bad in [
        "MARKER".to_owned(),
        good.replace("en-coding-01", "MARKER"),
        good.replace(r#""lang":"en""#, r#""lang":"MARKER""#),
        good.replace(r#""category":"coding""#, r#""category":"MARKER""#),
        good.replace(r#""text":"MARKER""#, r#""text":["MARKER"]"#),
        good.replace('}', r#","MARKER":1}"#),
        // The same id twice.
        good.clone(),
    ] {
        let error = parse_prompts(&format!("{good}\n{bad}"))
            .err()
            .expect("refused");
        assert!(error.contains("line 2"), "{error}");
        assert!(!error.contains("MARKER"), "{error}");
    }
    assert!(parse_prompts("").is_err());
}

// --- interval ----------------------------------------------------------------------------------------------------

#[test]
fn the_interval_of_a_fixed_case() {
    // Computed apart from this code: SplitMix64 with seed 0x0D18, 10000 samples, the 250th and 9750th sum.
    let mut differences = vec![1; 6];
    differences.extend([-1; 2]);
    differences.extend([0; 12]);
    assert_eq!(
        interval(&differences),
        Some(Interval {
            low: -1,
            high: 9,
            n: 20
        })
    );
    let mut differences = vec![1; 30];
    differences.extend([-1; 10]);
    differences.extend([0; 280]);
    let expected = Interval {
        low: 8,
        high: 32,
        n: 320,
    };
    assert_eq!(interval(&differences), Some(expected));
    assert_eq!(interval(&differences), Some(expected));
    assert_eq!(interval(&[]), None);
}

#[test]
fn the_difference_to_keywords_is_paired_by_prompt() {
    let snapshot = snapshot(&[("m-a", &[("coding", 0.9)])], "m-a", &[]);
    let keywords = run_on(&snapshot, &[line("en", "coding", 1, "Hello")]);
    let better = run_on(&snapshot, &[line("en", "coding", 1, "Debug this code")]);
    let paired = Paired::new(&better, &keywords).unwrap();
    assert_eq!((paired.n(), paired.difference()), (1, 1));
    assert_eq!(Some(paired.interval()), interval(&[1]));
    let other = run_on(&snapshot, &[line("en", "coding", 2, "Debug this code")]);
    assert_eq!(Paired::new(&other, &keywords), None);
    assert_eq!(Paired::new(&answers(0, 0), &answers(0, 0)), None);
}

/// `n` answered prompts of which the first `correct` are right.
fn answers(correct: u32, n: u32) -> Evaluation {
    Evaluation {
        outcomes: (0..n)
            .map(|i| Outcome {
                id: i.to_string(),
                category: Category::Coding,
                lang: 0,
                detected: String::new(),
                correct: i < correct,
                lost: None,
            })
            .collect(),
    }
}

fn paired(variant: u32, keywords: u32, n: u32) -> Option<Paired> {
    Paired::new(&answers(variant, n), &answers(keywords, n))
}

// --- decision rule -----------------------------------------------------------------------------------------------

/// Overall of 800, each of the eight categories of 100, each language of 400, all with the same share.
fn shares(overall: u32) -> Shares {
    Shares {
        overall: tally(overall, 800),
        categories: [tally(overall / 8, 100); 8],
        languages: [tally(overall / 2, 400); 2],
    }
}

/// 100 prompts that lose `lost` in total.
fn quality(lost: f64) -> Quality {
    Quality {
        lost,
        counted: 100,
        left_out: 0,
        p95: 0.0,
    }
}

fn fast() -> Runtime {
    let latency = Latency {
        p50_ns: 1_000_000,
        p95_ns: 2_000_000,
        max_ns: 3_000_000,
        runs: 2000,
    };
    Runtime {
        latency: Some([latency; 2]),
        peak_memory_bytes: Some(100 << 20),
        ..Runtime::default()
    }
}

/// `correct` of 800.
fn keywords(correct: u32) -> Measured {
    Measured {
        quality: Some(quality(5.0)),
        runtime: fast(),
        ..Measured::new(shares(correct))
    }
}

/// A local variant that meets all of step 2 against keywords with at most `correct - 40`.
fn local(correct: u32) -> Measured {
    Measured {
        quality: Some(quality(5.0)),
        runtime: fast(),
        licences: Some(true),
        files: Some(true),
        delivery: Some(true),
        ..Measured::new(shares(correct))
    }
}

/// The rule, with every local variant that brings no paired value paired against the keywords beside it.
fn verdict(variants: &[(Variant, Measured)]) -> Verdict {
    let mut measured: BTreeMap<_, _> = variants.iter().cloned().collect();
    if let Some(k) = measured.get(&Keywords).map(|k| k.shares.overall) {
        for (_, m) in measured.iter_mut().filter(|(v, _)| **v != Keywords) {
            m.paired = m
                .paired
                .or_else(|| paired(m.shares.overall.correct, k.correct, k.total));
        }
    }
    apply(&measured)
}

fn choice(variants: &[(Variant, Measured)]) -> Option<Variant> {
    verdict(variants).choice
}

use Variant::{B1, B2, C1, C2, Keywords};

/// 84 %, 90 % and so on of 800.
fn percent(p: u32) -> u32 {
    p * 8
}

#[test]
fn rows_of_the_decision_table() {
    let k84 = (Keywords, keywords(percent(84)));
    let k79 = (Keywords, keywords(percent(79)));
    let no_delivery = Measured {
        delivery: None,
        ..local(percent(93))
    };

    assert_eq!(
        choice(&[k84.clone(), (B1, local(percent(86)))]),
        Some(Keywords)
    );
    assert_eq!(choice(&[k84.clone(), (B1, local(percent(90)))]), Some(B1));
    // 79 % and 82 %, every slice above 65 %: stop and ask.
    assert_eq!(choice(&[k79.clone(), (B1, local(percent(82)))]), None);
    assert_eq!(choice(&[k79.clone(), (B1, local(percent(85)))]), Some(B1));
    // 85 % with one slice at 60 %.
    let mut slice = keywords(percent(85));
    slice.shares.categories[0] = tally(60, 100);
    assert_eq!(choice(&[(Keywords, slice), (B1, local(percent(79)))]), None);
    assert_eq!(
        choice(&[
            k84.clone(),
            (B2, no_delivery.clone()),
            (B1, local(percent(90)))
        ]),
        Some(B1)
    );
    assert_eq!(choice(&[k79, (B2, no_delivery)]), None);
    // A valid pin, matching local files and no CI fetch yet: delivery in M0 counts as proven.
    assert_eq!(choice(&[k84.clone(), (B2, local(percent(93)))]), Some(B2));
    // b2 and c2 not measured, b1 and c1 miss the gain.
    assert_eq!(
        choice(&[k84, (B1, local(percent(86))), (C1, local(percent(88)))]),
        Some(Keywords)
    );
}

#[test]
fn the_floor_exactly_met_and_just_missed() {
    assert_eq!(choice(&[(Keywords, keywords(640))]), Some(Keywords));
    assert_eq!(choice(&[(Keywords, keywords(639))]), None);
    for category in 0..8 {
        let mut k = keywords(percent(84));
        k.shares.categories[category] = tally(65, 100);
        assert_eq!(choice(&[(Keywords, k.clone())]), Some(Keywords));
        k.shares.categories[category] = tally(64, 100);
        assert_eq!(choice(&[(Keywords, k.clone())]), None);
        // A slice without a prompt is not measured, not met.
        k.shares.categories[category] = tally(0, 0);
        assert_eq!(choice(&[(Keywords, k)]), None);
    }
    for language in 0..2 {
        let mut k = keywords(percent(84));
        k.shares.languages[language] = tally(260, 400);
        assert_eq!(choice(&[(Keywords, k.clone())]), Some(Keywords));
        k.shares.languages[language] = tally(259, 400);
        assert_eq!(choice(&[(Keywords, k)]), None);
    }
    assert_eq!(choice(&[]), None);
}

/// Whether b1 may ship beside keywords with 84 %.
fn ships(b1: Measured) -> bool {
    choice(&[(Keywords, keywords(672)), (B1, b1)]) == Some(B1)
}

#[test]
fn the_gain_exactly_met_and_just_missed() {
    // 5 points of 800 are 40 prompts.
    assert!(ships(local(712)));
    assert!(!ships(local(711)));

    let with = |change: &dyn Fn(&mut Measured)| {
        let mut b1 = local(736);
        change(&mut b1);
        ships(b1)
    };
    assert!(with(&|_| {}));
    // No language more than 2 points worse: keywords have 336 of 400.
    for language in 0..2 {
        assert!(with(&|m| m.shares.languages[language] = tally(328, 400)));
        assert!(!with(&|m| m.shares.languages[language] = tally(327, 400)));
    }
    // Quality lost not higher: keywords have a sum of 5000 over 100 prompts.
    assert!(with(&|m| m.quality = Some(quality(5.0))));
    assert!(!with(&|m| m.quality = Some(quality(5.001))));
    assert!(!with(&|m| m.quality = None));
    assert!(!with(&|m| m.quality = Some(Quality {
        counted: 0,
        ..quality(0.0)
    })));
    // The floor binds local variants too.
    assert!(!with(&|m| m.shares.categories[3] = tally(64, 100)));
    // Gates without a value count as not met.
    assert!(!with(&|m| m.licences = None));
    assert!(!with(&|m| m.licences = Some(false)));
    assert!(!with(&|m| m.files = None));
    // Delivery is a condition of b2 and c2 only.
    assert!(with(&|m| m.delivery = None));
    assert_eq!(
        choice(&[
            (Keywords, keywords(672)),
            (
                C2,
                Measured {
                    delivery: Some(false),
                    ..local(736)
                }
            )
        ]),
        Some(Keywords)
    );
    // Without measured keywords no local variant has a gain.
    assert_eq!(choice(&[(B1, local(736))]), None);
    // The same number of prompts, or nothing can be compared.
    assert!(!with(&|m| m.shares.overall = tally(736, 801)));
}

/// 40 prompts, keywords with 34 correct; every slice of both meets the floor.
fn forty(overall: u32) -> Shares {
    let extra = overall - 32;
    let mut categories = [tally(4, 5); 8];
    for slice in categories.iter_mut().take(extra as usize) {
        slice.correct = 5;
    }
    Shares {
        overall: tally(overall, 40),
        categories,
        languages: [tally(overall / 2, 20); 2],
    }
}

/// b1 with `correct` of 40 beside keywords with 34, with the paired value as given.
fn of_forty(correct: u32, paired: Option<Paired>) -> Vec<Condition> {
    let k = Measured {
        shares: forty(34),
        ..keywords(672)
    };
    let b1 = Measured {
        shares: forty(correct),
        paired,
        ..local(736)
    };
    apply(&BTreeMap::from([(Keywords, k), (B1, b1)])).unmet[&B1].clone()
}

#[test]
fn the_interval_lies_above_zero() {
    // Computed apart from this code: 2 prompts gained of 40 give 0 to 5, 4 give 1 to 8.
    let low = |correct| paired(correct, 34, 40).unwrap().interval().low;
    assert_eq!((low(36), low(38)), (0, 1));
    assert_eq!(of_forty(36, paired(36, 34, 40)), [Condition::Interval]);
    assert_eq!(of_forty(38, paired(38, 34, 40)), []);
}

#[test]
fn a_paired_value_counts_only_for_its_own_shares() {
    let both = [Condition::Gain, Condition::Interval];
    assert_eq!(of_forty(38, None), both);
    assert_eq!(of_forty(38, paired(0, 0, 0)), both);
    assert_eq!(of_forty(38, paired(1, 0, 1)), both);
    // Another pair of variants: another difference, or the same difference over other prompts.
    assert_eq!(of_forty(38, paired(39, 34, 40)), both);
    assert_eq!(of_forty(38, paired(5, 1, 41)), both);

    // The report shows neither cell then.
    let row = |paired| {
        let measured = BTreeMap::from([
            (Keywords, keywords(672)),
            (
                B1,
                Measured {
                    paired,
                    ..local(736)
                },
            ),
        ]);
        let text = render(&Part::Tuning, "abc", None, &measured);
        let table = text.split("### Quality and difference").nth(1).unwrap();
        table
            .lines()
            .find(|l| l.starts_with("| (b1)"))
            .unwrap()
            .to_owned()
    };
    assert!(row(self::paired(736, 672, 800)).contains("| +8.0 |"));
    for other in [None, self::paired(1, 0, 1), self::paired(737, 672, 800)] {
        assert!(row(other).ends_with("| *not measured* | *not measured* |"));
    }
}

// --- quality lost, unrounded -------------------------------------------------------------------------------------

#[test]
fn a_loss_below_the_shown_digits_is_higher_than_none() {
    // "Hello there" goes to the default m-b, which is 4e-10 below m-a.
    let models: &[(&str, &[(&str, f64)])] = &[
        ("m-a", &[("coding", 0.500_000_000_4)]),
        ("m-b", &[("coding", 0.5)]),
    ];
    let result = run_on(
        &snapshot(models, "m-b", &[]),
        &[line("en", "coding", 1, "Hello there")],
    );
    let quality = result.quality();
    assert!(quality.mean().unwrap() > 0.0 && quality.p95().unwrap() > 0.0);
    let v = verdict(&[
        (
            Keywords,
            Measured {
                quality: Some(Quality {
                    lost: 0.0,
                    ..quality
                }),
                ..keywords(672)
            },
        ),
        (
            B1,
            Measured {
                quality: Some(quality),
                ..local(736)
            },
        ),
    ]);
    assert_eq!(v.unmet[&B1], [Condition::Quality]);
}

/// b1 at 736/800 beside keywords at 672/800, all other gates met, with these mean losses.
fn with_mean_losses(keywords_mean: f64, b1_mean: f64) -> Verdict {
    let of = |lost| Quality {
        lost,
        counted: 1,
        left_out: 0,
        p95: 0.0,
    };
    verdict(&[
        (
            Keywords,
            Measured {
                quality: Some(of(keywords_mean)),
                ..keywords(672)
            },
        ),
        (
            B1,
            Measured {
                quality: Some(of(b1_mean)),
                ..local(736)
            },
        ),
    ])
}

#[test]
fn the_allowance_bounds_the_difference_of_the_means() {
    // The difference is above 1e-12, though 0.1 + 1e-12 rounds to the mean of b1.
    let above = with_mean_losses(0.1, 0.100_000_000_001_000_01);
    assert_eq!(above.choice, Some(Keywords));
    assert_eq!(above.unmet[&B1], [Condition::Quality]);
    for mean in [0.0, 0.1] {
        let within = with_mean_losses(mean, mean + 5e-13);
        assert_eq!(within.choice, Some(B1));
        assert_eq!(within.unmet[&B1], []);
    }
}

#[test]
fn equal_losses_on_other_prompts_are_not_higher_in_any_order() {
    let of = |losses: [f64; 3]| {
        let mut evaluation = answers(0, 3);
        for (outcome, lost) in evaluation.outcomes.iter_mut().zip(losses) {
            outcome.lost = Some(lost);
        }
        evaluation.quality()
    };
    let not_higher = |variant: Quality, against: Quality| {
        let v = verdict(&[
            (
                Keywords,
                Measured {
                    quality: Some(against),
                    ..keywords(672)
                },
            ),
            (
                B1,
                Measured {
                    quality: Some(variant),
                    ..local(736)
                },
            ),
        ]);
        !v.unmet[&B1].contains(&Condition::Quality)
    };
    let orders = [
        [0, 1, 2],
        [0, 2, 1],
        [1, 0, 2],
        [1, 2, 0],
        [2, 0, 1],
        [2, 1, 0],
    ];
    let a = [97.0 / 700.0, 97.0 / 700.0, 107.0 / 700.0];
    let b = [0.14, 0.29, 0.0];
    for one in orders {
        for other in orders {
            let (a, b) = (of(one.map(|i| a[i])), of(other.map(|i| b[i])));
            assert!(not_higher(a, b) && not_higher(b, a), "{a:?} {b:?}");
        }
    }
}

#[test]
fn p95_is_the_nearest_rank_of_the_unrounded_losses() {
    let mut evaluation = answers(0, 20);
    for (i, outcome) in evaluation.outcomes.iter_mut().enumerate() {
        outcome.lost = Some(i as f64 * 1e-10);
    }
    // The 19th of 20.
    assert_eq!(evaluation.quality().p95(), Some(18.0 * 1e-10));
    assert_eq!(answers(0, 2).quality().p95(), None);
    assert_eq!(answers(0, 2).quality().mean(), None);
}

#[test]
fn the_latency_and_memory_gates() {
    let latency = |p95: u64| {
        let mut runtime = fast();
        runtime.latency = runtime.latency.map(|mut l| {
            l[1].p95_ns = p95;
            l
        });
        runtime
    };
    assert!(ships(Measured {
        runtime: latency(29_999_999),
        ..local(736)
    }));
    assert!(!ships(Measured {
        runtime: latency(30_000_000),
        ..local(736)
    }));
    assert!(!ships(Measured {
        runtime: Runtime::default(),
        ..local(736)
    }));
    let memory = |bytes: u64| Runtime {
        peak_memory_bytes: Some(bytes),
        ..fast()
    };
    assert!(ships(Measured {
        runtime: memory(224 << 20),
        ..local(736)
    }));
    assert!(!ships(Measured {
        runtime: memory((224 << 20) + 1),
        ..local(736)
    }));

    // Keywords: a missed or unmeasured gate does not block the floor rule, but is shown.
    for (p95, shown) in [(4_999_999, false), (5_000_000, true)] {
        let v = verdict(&[(
            Keywords,
            Measured {
                runtime: latency(p95),
                ..keywords(672)
            },
        )]);
        assert_eq!(v.choice, Some(Keywords));
        assert_eq!(v.unmet[&Keywords].contains(&Condition::Latency), shown);
    }
    let v = verdict(&[(
        Keywords,
        Measured {
            runtime: Runtime::default(),
            ..keywords(672)
        },
    )]);
    assert_eq!(v.choice, Some(Keywords));
    assert_eq!(v.unmet[&Keywords], [Condition::Latency, Condition::Memory]);
}

#[test]
fn within_one_point_of_the_best_the_order_decides() {
    let k = (Keywords, keywords(percent(80)));
    // 1 point of 800 are 8 prompts.
    assert_eq!(
        choice(&[k.clone(), (B1, local(752)), (B2, local(760))]),
        Some(B1)
    );
    assert_eq!(
        choice(&[k.clone(), (B1, local(751)), (B2, local(760))]),
        Some(B2)
    );
    // A variant that may not ship is not the best.
    let unfit = Measured {
        licences: None,
        ..local(780)
    };
    assert_eq!(
        choice(&[k.clone(), (B1, local(752)), (B2, unfit)]),
        Some(B1)
    );
    let mut all = vec![k];
    all.extend([C2, B2, C1, B1].map(|v| (v, local(752))));
    for expected in [B1, C1, B2, C2] {
        assert_eq!(choice(&all), Some(expected));
        all.retain(|(v, _)| *v != expected);
    }
    assert_eq!(choice(&all), Some(Keywords));
}

// --- the report and its markers ----------------------------------------------------------------------------------

#[test]
fn the_report_has_a_row_for_every_variant() {
    let measured = BTreeMap::from([(Keywords, keywords(672))]);
    let text = render(&Part::Tuning, "abc", None, &measured);
    assert!(text.contains("no decision"));
    assert!(!text.contains("Decision:"));
    assert!(!text.contains("SHA-256"));
    for name in ["(a) keywords", "(b1)", "(b2)", "(c1)", "(c2)"] {
        assert!(text.matches(&format!("\n| {name}")).count() >= 5, "{name}");
    }
    assert!(text.contains("not measured"));
    for column in [
        "coding-security",
        "general",
        "Left out",
        "95 % interval",
        "p50",
        "p95",
        "Peak memory",
        "File size",
        "Build time",
        "Peak build memory",
        "abc",
    ] {
        assert!(text.contains(column), "{column}");
    }
    assert_eq!(text, render(&Part::Tuning, "abc", None, &measured));

    let stop = render(
        &Part::Final {
            sha256: "f00".to_owned(),
        },
        "abc",
        None,
        &BTreeMap::new(),
    );
    assert!(stop.contains("Decision: stop and ask the owner"));
    assert!(stop.contains("SHA-256 of `prompts.jsonl`: `f00`"));
    let keywords = render(
        &Part::Final {
            sha256: "f00".to_owned(),
        },
        "abc",
        None,
        &measured,
    );
    assert!(keywords.contains("Decision: (a) keywords"));
}

#[test]
fn only_the_part_between_the_markers_changes() {
    let mut file = b"# Title\r\n\xff not text \n".to_vec();
    file.extend(format!("{BEGIN}\nold\n{END}\r\ntail without newline").bytes());
    let new = replace_section(&file, "new\n").unwrap();
    let mut expected = b"# Title\r\n\xff not text \n".to_vec();
    expected.extend(format!("{BEGIN}\nnew\n{END}\r\ntail without newline").bytes());
    assert_eq!(new, expected);
    assert_eq!(replace_section(&new, "new\n").unwrap(), expected);

    for bad in [
        String::new(),
        format!("{BEGIN}\n"),
        format!("{END}\n"),
        format!("{BEGIN}\n{BEGIN}\n{END}\n"),
        format!("{BEGIN}\n{END}\n{END}\n"),
        format!("{END}\n{BEGIN}\n"),
        format!("{BEGIN}\n{END}\nsee {END}\n"),
        format!("see {BEGIN}\n{END}\n"),
        format!("{BEGIN} more\n{END}\n"),
    ] {
        assert!(replace_section(bad.as_bytes(), "new\n").is_err(), "{bad}");
    }
    // The new part must not bring a marker of its own.
    assert!(replace_section(&file, &format!("{END}\n")).is_err());
}

#[test]
fn a_failed_write_leaves_the_old_file_and_no_other() {
    let repo = Repo::new("write");
    let list = || {
        let mut names: Vec<_> = std::fs::read_dir(repo.0.join("router/eval"))
            .unwrap()
            .map(|e| e.unwrap().file_name())
            .collect();
        names.sort();
        names
    };
    let before = (list(), repo.read(RESULT));
    // A directory cannot be replaced by a file: the new file is written, the rename fails.
    std::fs::create_dir(repo.0.join("router/eval/dir")).unwrap();
    assert!(replace_file(&repo.0.join("router/eval/dir"), b"new").is_err());
    std::fs::remove_dir(repo.0.join("router/eval/dir")).unwrap();
    assert_eq!((list(), repo.read(RESULT)), before);
    // A file that is already where the new one would go is not written over.
    repo.write("router/eval/RESULT.md.new", "kept");
    assert!(replace_file(&repo.0.join(RESULT), b"new").is_err());
    assert!(repo.run(&["report"]).is_err());
    assert_eq!(repo.read("router/eval/RESULT.md.new"), "kept");
    assert_eq!(repo.read(RESULT), before.1);
    std::fs::remove_file(repo.0.join("router/eval/RESULT.md.new")).unwrap();
    replace_file(&repo.0.join(RESULT), b"new").unwrap();
    assert_eq!((list(), repo.read(RESULT).as_str()), (before.0, "new"));
}

// --- the program in throwaway repositories -----------------------------------------------------------------------

struct Repo(PathBuf);

impl Drop for Repo {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.0);
    }
}

const RESULT: &str = "router/eval/RESULT.md";
const PROMPTS: &str = "router/testdata/eval/prompts.jsonl";
/// `sha256sum` of the file that `Repo::new` writes.
const PROMPTS_SHA: &str = "7e2275d52aab0071c7f8e428c509aaef30f791dc08f7a309ca36b882fb1dcd6b";

fn final_prompts() -> String {
    format!(
        "{}\n{}\n",
        line("en", "coding", 1, "Debug this code MARKER"),
        line("de", "general", 1, "MARKER Guten Morgen")
    )
}

impl Repo {
    fn new(name: &str) -> Self {
        let path = std::env::temp_dir().join(format!("router-eval-{}-{name}", std::process::id()));
        let _ = std::fs::remove_dir_all(&path);
        std::fs::create_dir_all(path.join("router/eval")).unwrap();
        std::fs::create_dir_all(path.join("router/testdata/eval")).unwrap();
        let repo = Self(path);
        let models = Path::new(env!("CARGO_MANIFEST_DIR")).join("../testdata/eval/models.json");
        std::fs::copy(models, repo.0.join("router/testdata/eval/models.json")).unwrap();
        repo.write(RESULT, &format!("before\n{BEGIN}\n{END}\nafter\n"));
        repo.write(
            "router/testdata/eval/tune.jsonl",
            &format!("{}\n", line("en", "coding", 2, "MARKER hello")),
        );
        repo.git(&["init", "--quiet"]);
        repo.commit();
        repo
    }

    fn write(&self, file: &str, content: &str) {
        std::fs::write(self.0.join(file), content).unwrap();
    }

    fn read(&self, file: &str) -> String {
        std::fs::read_to_string(self.0.join(file)).unwrap()
    }

    fn git(&self, arguments: &[&str]) {
        let mut git = Command::new("git");
        for name in [
            "GIT_DIR",
            "GIT_WORK_TREE",
            "GIT_INDEX_FILE",
            "GIT_COMMON_DIR",
        ] {
            git.env_remove(name);
        }
        // A throwaway repository: no configuration, hook or signature of the machine.
        git.env("GIT_CONFIG_GLOBAL", "/dev/null")
            .env("GIT_CONFIG_SYSTEM", "/dev/null")
            .env("GIT_AUTHOR_NAME", "eval")
            .env("GIT_AUTHOR_EMAIL", "eval@example.com")
            .env("GIT_COMMITTER_NAME", "eval")
            .env("GIT_COMMITTER_EMAIL", "eval@example.com");
        assert!(
            git.arg("-C")
                .arg(&self.0)
                .args(arguments)
                .status()
                .unwrap()
                .success()
        );
    }

    fn commit(&self) {
        self.git(&["add", "--all"]);
        self.git(&["commit", "--quiet", "--message", "test"]);
    }

    /// A debug build, except for `--final`, which needs a release build and gets fixed measured values.
    fn run(&self, arguments: &[&str]) -> Result<String, String> {
        let release = arguments.contains(&"--final");
        self.run_as(release, fixed_runtime, arguments)
    }

    fn run_as(
        &self,
        release: bool,
        runtime: fn(&Path, Variant) -> Result<Runtime, String>,
        arguments: &[&str],
    ) -> Result<String, String> {
        let arguments: Vec<String> = arguments.iter().map(|a| (*a).to_owned()).collect();
        let build = Build {
            release,
            program: PathBuf::from(env!("CARGO_BIN_EXE_router-eval")),
            runtime,
        };
        run(&arguments, &self.0, &build).map(|output| output.text)
    }
}

fn fixed_runtime(_: &Path, _: Variant) -> Result<Runtime, String> {
    Ok(fast())
}

/// Other times and another peak at every call, all within the gates.
fn other_runtime(_: &Path, _: Variant) -> Result<Runtime, String> {
    static CALLS: AtomicU64 = AtomicU64::new(1);
    let call = CALLS.fetch_add(1, Ordering::Relaxed);
    let latency = Latency {
        p50_ns: 1_000 * call,
        p95_ns: 2_000 * call,
        max_ns: 3_000 * call,
        runs: 2000,
    };
    Ok(Runtime {
        latency: Some([latency; 2]),
        peak_memory_bytes: Some(call << 20),
        ..Runtime::default()
    })
}

fn failing_runtime(_: &Path, _: Variant) -> Result<Runtime, String> {
    Err("the memory child failed".to_owned())
}

fn no_runtime(_: &Path, _: Variant) -> Result<Runtime, String> {
    panic!("a debug build measures nothing")
}

/// The report without the table of times and memory, and that table's keyword row.
fn split_times(report: &str) -> (String, String) {
    let row = report
        .split("### Latency and memory")
        .nth(1)
        .unwrap()
        .lines()
        .find(|l| l.starts_with("| (a) keywords |"))
        .unwrap();
    (report.replace(row, ""), row.to_owned())
}

#[test]
fn a_release_report_measures_in_the_same_run_and_only_those_values_differ() {
    let repo = Repo::new("runtime");
    repo.run_as(true, other_runtime, &["report"]).unwrap();
    let (first, first_row) = split_times(&repo.read(RESULT));
    repo.run_as(true, other_runtime, &["report"]).unwrap();
    let (second, second_row) = split_times(&repo.read(RESULT));
    assert_ne!(first_row, second_row);
    assert_eq!(first, second);
    assert!(!first_row.contains("not measured"), "{first_row}");
    assert!(first.contains("| (a) keywords | met | met |"), "{first}");
    assert!(first.contains("Latency and memory were measured in this run"));
    assert!(first.contains("2000 sequential runs") && first.contains(" CPUs, "));
    assert!(!first.contains("repeated once"));
}

#[test]
fn a_debug_report_fills_no_time_and_passes_no_gate() {
    let repo = Repo::new("debug");
    repo.run_as(false, no_runtime, &["report"]).unwrap();
    let report = repo.read(RESULT);
    let (_, row) = split_times(&report);
    assert_eq!(row.matches("*not measured*").count(), 7);
    assert!(report.contains("debug build"));
    assert!(report.contains("| (a) keywords | *not measured* | *not measured* |"));
    // The one measurement of the final part needs the release build.
    repo.write(PROMPTS, &final_prompts());
    repo.commit();
    let error = repo
        .run_as(false, no_runtime, &["report", "--final"])
        .unwrap_err();
    assert!(error.contains("release build"), "{error}");
    assert_eq!(repo.read(RESULT), report);
}

#[test]
fn a_failed_measurement_writes_no_report() {
    let repo = Repo::new("crash");
    let before = repo.read(RESULT);
    let error = repo.run_as(true, failing_runtime, &["report"]).unwrap_err();
    assert!(error.contains("memory child"), "{error}");
    assert_eq!(repo.read(RESULT), before);
}

#[test]
fn a_directory_on_the_way_to_the_result_that_is_a_link_is_refused() {
    for (name, directory) in [("link-router", "router"), ("link-eval", "router/eval")] {
        let repo = Repo::new(name);
        let before = repo.read(RESULT);
        let moved = repo.0.join("moved");
        std::fs::rename(repo.0.join(directory), &moved).unwrap();
        std::os::unix::fs::symlink(&moved, repo.0.join(directory)).unwrap();
        let error = repo.run(&["report"]).unwrap_err();
        assert!(
            error.contains(&format!("{directory} is a symbolic link")),
            "{error}"
        );
        assert_eq!(repo.read(RESULT), before);
        assert!(!repo.exists("router/eval/RESULT.md.new"));
    }
}

#[test]
fn a_left_over_file_and_another_write_error_are_told_apart() {
    let left = write_error(&std::io::Error::from(std::io::ErrorKind::AlreadyExists));
    let other = write_error(&std::io::Error::from(std::io::ErrorKind::PermissionDenied));
    assert!(left.contains("RESULT.md.new is left over"), "{left}");
    assert!(
        other.contains("cannot be written") && !other.contains("left over"),
        "{other}"
    );
    let repo = Repo::new("left-over");
    repo.write("router/eval/RESULT.md.new", "kept");
    assert_eq!(repo.run(&["report"]).unwrap_err(), left);
}

#[test]
fn without_final_the_test_part_is_not_opened() {
    // There is no prompts.jsonl at all.
    let repo = Repo::new("tuning");
    for command in ["accuracy", "quality", "report"] {
        let output = repo.run(&[command]).unwrap();
        assert!(!output.contains("MARKER"), "{command}");
    }
    let report = repo.read(RESULT);
    assert!(report.starts_with(&format!("before\n{BEGIN}\n")));
    assert!(report.ends_with(&format!("{END}\nafter\n")));
    assert!(report.contains("no decision") && !report.contains("MARKER"));
    assert!(!report.contains("with changes"));
    // The same input gives the same bytes, also when the report itself is the only change.
    repo.run(&["report"]).unwrap();
    assert_eq!(repo.read(RESULT), report);
    repo.write("new-file", "x");
    repo.run(&["report"]).unwrap();
    assert!(repo.read(RESULT).contains("with changes"));
    // Only the report reads the test part.
    assert!(repo.run(&["accuracy", "--final"]).is_err());
    assert!(repo.run(&["quality", "--final"]).is_err());
    assert!(repo.run(&["unknown"]).is_err());
}

#[test]
fn final_applies_the_rule_and_records_the_checksum() {
    let repo = Repo::new("final");
    repo.write(PROMPTS, &final_prompts());
    repo.commit();
    let output = repo.run(&["report", "--final"]).unwrap();
    assert!(output.contains(PROMPTS_SHA), "{output}");
    assert!(output.contains("Decision: stop and ask the owner"));
    assert!(!output.contains("MARKER"));
    let report = repo.read(RESULT);
    assert!(report.contains(&format!("SHA-256 of `prompts.jsonl`: `{PROMPTS_SHA}`")));
    assert!(report.contains("Decision: stop and ask the owner") && !report.contains("MARKER"));

    // The worktree now has the report as a change, which --final refuses.
    assert!(repo.run(&["report", "--final"]).is_err());
    repo.commit();
    repo.run(&["report", "--final"]).unwrap();
    repo.commit();
    // A report on the tuning part would remove the one measurement.
    let report = repo.read(RESULT);
    assert!(repo.run(&["report"]).is_err());
    assert_eq!(repo.read(RESULT), report);
    // A changed test prompt makes the result invalid.
    repo.write(
        PROMPTS,
        &final_prompts().replace("Guten Morgen", "Guten Abend"),
    );
    repo.commit();
    let error = repo.run(&["report", "--final"]).unwrap_err();
    assert!(
        error.contains("SHA-256") && !error.contains("MARKER"),
        "{error}"
    );
    assert_eq!(repo.read(RESULT), report);
}

#[test]
fn final_refuses_a_worktree_with_changes() {
    let repo = Repo::new("dirty");
    repo.write(PROMPTS, &final_prompts());
    // Untracked.
    assert!(repo.run(&["report", "--final"]).is_err());
    repo.commit();
    let before = repo.read(RESULT);
    repo.write("new-file", "x");
    assert!(repo.run(&["report", "--final"]).is_err());
    repo.commit();
    // A change that Git is told to hide.
    repo.git(&["update-index", "--assume-unchanged", "new-file"]);
    repo.write("new-file", "y");
    assert!(repo.run(&["report", "--final"]).is_err());
    assert_eq!(repo.read(RESULT), before);
}

#[test]
fn a_bad_marker_changes_nothing() {
    let repo = Repo::new("marker");
    let content = format!("{END}\n{BEGIN}\n");
    repo.write(RESULT, &content);
    assert!(repo.run(&["report"]).is_err());
    assert_eq!(repo.read(RESULT), content);
}

// --- what Git is told to read and write --------------------------------------------------------------------------

impl Repo {
    /// Appends to the configuration of the throwaway repository.
    fn configure(&self, content: &str) {
        let file = self.0.join(".git/config");
        let mut config = std::fs::read_to_string(&file).unwrap();
        config.push_str(content);
        std::fs::write(file, config).unwrap();
    }

    /// A new modification time for a tracked file, so that Git's stored entry no longer matches it.
    fn touch(&self, file: &str) {
        let file = std::fs::File::options()
            .write(true)
            .open(self.0.join(file))
            .unwrap();
        file.set_modified(std::time::UNIX_EPOCH + std::time::Duration::from_secs(1_000_000))
            .unwrap();
    }

    fn exists(&self, file: &str) -> bool {
        self.0.join(file).exists()
    }
}

#[test]
fn a_tuning_report_never_reads_the_test_part_through_git() {
    let repo = Repo::new("frozen");
    repo.write(PROMPTS, &final_prompts());
    // Git runs a clean filter whenever it reads the content of the file, so the filter shows every read.
    repo.configure("[filter \"watch\"]\n\tclean = touch .git/opened; cat\n");
    repo.write(".git/info/attributes", &format!("{PROMPTS} filter=watch\n"));
    repo.commit();
    std::fs::remove_file(repo.0.join(".git/opened")).unwrap();
    repo.touch(PROMPTS);
    repo.run(&["report"]).unwrap();
    assert!(!repo.exists(".git/opened"));
    assert!(!repo.read(RESULT).contains("with changes"));
    // The filter does see a read.
    repo.git(&["status", "--porcelain"]);
    assert!(repo.exists(".git/opened"));
}

#[test]
fn git_runs_no_file_system_monitor_and_keeps_its_index() {
    let repo = Repo::new("locks");
    repo.configure("[core]\n\tfsmonitor = touch .git/monitored; false\n");
    repo.touch("router/testdata/eval/tune.jsonl");
    let index = std::fs::read(repo.0.join(".git/index")).unwrap();
    let _ = std::fs::remove_file(repo.0.join(".git/monitored"));
    repo.run(&["report"]).unwrap();
    assert!(!repo.exists(".git/monitored"));
    assert_eq!(std::fs::read(repo.0.join(".git/index")).unwrap(), index);
}

#[test]
fn a_result_file_that_is_a_link_is_refused() {
    let repo = Repo::new("link");
    let content = repo.read(RESULT);
    repo.write("target", &content);
    std::fs::remove_file(repo.0.join(RESULT)).unwrap();
    std::os::unix::fs::symlink(repo.0.join("target"), repo.0.join(RESULT)).unwrap();
    assert!(repo.run(&["report"]).is_err());
    assert_eq!(repo.read("target"), content);
    assert!(repo.0.join(RESULT).is_symlink());
}

#[test]
fn quality_without_any_evidence_is_not_measured() {
    let repo = Repo::new("no-evidence");
    repo.write(
        "router/testdata/eval/models.json",
        &json!({"schema": 1, "default_profile": "all", "clients": {}, "categories": {},
            "profiles": {"all": {"models": ["m-a"], "default_model": "m-a", "reasoning_effort": ""}},
            "models": {"m-a": {"strengths": [], "weaknesses": [], "benchmarks": {}}}})
        .to_string(),
    );
    repo.write(
        "router/testdata/eval/tune.jsonl",
        &format!("{}\n", line("en", "general", 1, "Hello there")),
    );
    let output = repo.run(&["quality"]).unwrap();
    assert!(
        output.contains("mean not measured\np95 not measured\n"),
        "{output}"
    );
}

// --- a missed gate of keywords goes to the owner -------------------------------------------------------------------

/// Every category in both languages, each with a keyword of its own, so keywords meet the floor.
fn floor_prompts() -> String {
    [
        ("coding-security", "xss"),
        ("coding", "debug"),
        ("reasoning", "puzzle"),
        ("summarization", "recap"),
        ("instruction-following", "bullet points"),
        ("creative-writing", "haiku"),
        ("factual-qa", "capital of"),
        ("general", "hello"),
    ]
    .iter()
    .flat_map(|(category, text)| {
        ["en", "de"].map(|lang| format!("{}\n", line(lang, category, 1, text)))
    })
    .collect()
}

fn slow_and_unreadable(_: &Path, _: Variant) -> Result<Runtime, String> {
    let mut runtime = fast();
    if let Some(sizes) = runtime.latency.as_mut() {
        sizes[1].p95_ns = 5_000_001;
    }
    runtime.peak_memory_bytes = None;
    Ok(runtime)
}

fn nothing_measured(_: &Path, _: Variant) -> Result<Runtime, String> {
    Ok(Runtime::default())
}

/// The decision line of the program and of the report, and the report.
fn final_with(
    name: &str,
    runtime: fn(&Path, Variant) -> Result<Runtime, String>,
) -> (String, String) {
    let repo = Repo::new(name);
    repo.write(PROMPTS, &floor_prompts());
    repo.commit();
    let output = repo.run_as(true, runtime, &["report", "--final"]).unwrap();
    let decision = output.lines().last().unwrap().to_owned();
    let report = repo.read(RESULT);
    assert!(report.contains(&format!("**{decision}**")), "{report}");
    (decision, report)
}

#[test]
fn keywords_with_both_gates_met_are_the_decision_as_before() {
    let (decision, report) = final_with("gates-met", fixed_runtime);
    assert_eq!(decision, "Decision: (a) keywords");
    assert!(report.contains("Latency and memory were measured in this run"));
}

#[test]
fn a_missed_or_missing_gate_of_keywords_goes_to_the_owner() {
    let (decision, report) = final_with("gates-missed", slow_and_unreadable);
    assert_eq!(
        decision,
        "Decision: (a) keywords; the owner must decide (D8): latency not met (16 KiB p95 5.000001 ms, \
         limit p95 < 5.000 ms), memory not measured"
    );
    assert!(
        report.contains("Latency was measured in this run"),
        "{report}"
    );
    assert!(report.contains("Peak memory is not measured"), "{report}");
    assert!(!report.contains("memory were measured"));

    let (decision, report) = final_with("gates-missing", nothing_measured);
    assert_eq!(
        decision,
        "Decision: (a) keywords; the owner must decide (D8): latency not measured, memory not measured"
    );
    assert!(
        report.contains("Latency and memory are not measured"),
        "{report}"
    );
    assert!(!report.contains("measured in this run"));
}

#[test]
fn a_peak_over_the_limit_is_named_with_all_its_bytes() {
    let mut k = keywords(672);
    k.runtime.peak_memory_bytes = Some((224 << 20) + 1);
    let measured = BTreeMap::from([(Keywords, k)]);
    assert_eq!(
        decision(&apply(&measured), &measured),
        "Decision: (a) keywords; the owner must decide (D8): memory not met (peak 224.0 MiB, 234881025 bytes, \
         limit at most 224.0 MiB)"
    );
}
