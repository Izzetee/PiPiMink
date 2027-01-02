//! Latency and memory of the M0 rows of design D8 of router-decision-api. No test depends on the speed of the machine:
//! times and peaks are fixed values, and what is really measured is only checked for its presence.
#![allow(
    clippy::unwrap_used,
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing,
    reason = "test helpers"
)]

use std::path::Path;
use std::process::Command;

use pipimink_router_core::classify::{Category, Classifier, KeywordClassifier};
use pipimink_router_core::score::Decision;
use pipimink_router_eval::measure::{
    RUNS, SIZES, VARIANTS, WARMUP_RUNS, Workload, cpu_name, input, latency_lines, memory_line,
    parse_child, parse_vm_hwm, peak_memory, repeated_once, summary,
};
use pipimink_router_eval::rule::{Latency, MEMORY_LIMIT_BYTES, Runtime, Variant};

const PROGRAM: &str = env!("CARGO_BIN_EXE_router-eval");

#[test]
fn the_inputs_have_the_exact_size_and_are_read_to_the_end() {
    assert_eq!(SIZES, [2048, 16384]);
    assert_eq!((RUNS, WARMUP_RUNS), (2000, 200));
    for size in SIZES {
        let input = input(size);
        assert_eq!(input.as_str().len(), size);
        // No keyword at all, so the classifier searches the whole text for every one of them.
        assert_eq!(
            KeywordClassifier.classify(input.as_str()),
            Category::General
        );
    }
}

#[test]
fn a_run_classifies_and_ranks_20_candidates() {
    assert_eq!(VARIANTS.len(), 1);
    let (variant, load) = VARIANTS[0];
    assert_eq!(variant, Variant::Keywords);
    let workload = Workload::new(load).unwrap();
    for size in SIZES {
        match workload.decide(input(size).as_str()) {
            Decision::Scored { reason, .. } => {
                assert!(reason.contains(" candidates=20 "), "{reason}");
                assert!(reason.contains("category=general "), "{reason}");
            }
            other => panic!("not scored: {other:?}"),
        }
    }
}

#[test]
fn percentiles_by_nearest_rank_rounded_up_to_microseconds() {
    // 1000, 2000, ... 20000 ns, in any order.
    let mut nanos: Vec<u128> = (1..=20).rev().map(|n| n * 1000).collect();
    let value = summary(&mut nanos).unwrap();
    assert_eq!(
        (value.p50_us, value.p95_us, value.max_us),
        (10, 19, 20),
        "{value:?}"
    );
    // A part of a microsecond counts as a whole one: never better than measured.
    let value = summary(&mut [4_999_001]).unwrap();
    assert_eq!(value.p95_us, 5_000);
    assert!(summary(&mut []).is_none());
}

fn latency(p95_us: u64) -> Latency {
    Latency {
        p50_us: 1,
        p95_us,
        max_us: 90_000,
    }
}

#[test]
fn every_latency_limit_exactly_met_and_just_missed() {
    for (variant, limit) in [
        (Variant::Keywords, 5_000),
        (Variant::B1, 30_000),
        (Variant::B2, 30_000),
        (Variant::C1, 30_000),
        (Variant::C2, 30_000),
    ] {
        assert_eq!(variant.p95_limit_us(), limit);
        assert!(latency(limit - 1).within(variant));
        assert!(!latency(limit).within(variant));
        let (text, passed) = latency_lines(variant, &[latency(limit - 1); 2], false);
        assert!(passed && text.matches(": ok\n").count() == 2, "{text}");
        for missed in 0..2 {
            let mut sizes = [latency(limit - 1); 2];
            sizes[missed] = latency(limit);
            let (text, passed) = latency_lines(variant, &sizes, false);
            assert!(!passed, "{text}");
            assert_eq!(text.lines().count(), 2);
            assert!(text.lines().nth(missed).unwrap().ends_with(": FAIL"));
        }
    }
    let (text, _) = latency_lines(Variant::Keywords, &[latency(1_234); 2], false);
    assert!(
        text.starts_with(
            "keywords: 2 KiB p50 0.001 ms, p95 1.234 ms, maximum 90.000 ms, 2000 sequential runs \
             after 200 warm-up runs that are not counted, limit p95 < 5.000 ms: ok\nkeywords: 16 KiB "
        ),
        "{text}"
    );
    assert!(!text.contains("repeated"));
    let (text, _) = latency_lines(Variant::Keywords, &[latency(1); 2], true);
    assert!(text.contains("repeated once"), "{text}");
}

#[test]
fn a_missed_latency_is_measured_once_more_and_no_more() {
    let run = |values: &[u64]| {
        let mut left = values.iter().copied();
        let (sizes, repeated) =
            repeated_once(Variant::Keywords, || [latency(left.next().unwrap()); 2]);
        (sizes[0].p95_us, repeated, left.count())
    };
    assert_eq!(run(&[4_999, 1]), (4_999, false, 1));
    assert_eq!(run(&[5_000, 4_999, 1]), (4_999, true, 1));
    assert_eq!(run(&[5_000, 6_000, 1]), (6_000, true, 1));
}

#[test]
fn the_memory_limit_exactly_met_just_missed_and_not_measured() {
    assert_eq!(MEMORY_LIMIT_BYTES, 224 << 20);
    let of = |bytes| Runtime {
        peak_memory_bytes: bytes,
        ..Runtime::default()
    };
    assert_eq!(of(Some(224 << 20)).memory_met(), Some(true));
    assert_eq!(of(Some((224 << 20) + 1)).memory_met(), Some(false));
    assert_eq!(of(None).memory_met(), None);

    let (text, passed) = memory_line(Variant::Keywords, Some(224 << 20));
    assert!(passed);
    assert_eq!(
        text,
        "keywords: peak memory 224.0 MiB, fresh process, 2000 sequential runs of the 16 KiB input, \
         limit at most 224.0 MiB: ok\n"
    );
    let (text, passed) = memory_line(Variant::Keywords, Some((224 << 20) + 1));
    assert!(!passed && text.ends_with(": FAIL\n"), "{text}");
    let (text, passed) = memory_line(Variant::Keywords, None);
    assert!(
        !passed && text.contains("peak memory not measured") && text.ends_with(": FAIL\n"),
        "{text}"
    );
    assert!(!text.contains("0.0 MiB,"), "{text}");
}

#[test]
fn only_the_one_expected_line_of_the_child_counts() {
    assert_eq!(parse_child(b"peak_bytes=4096\n"), Ok(Some(4096)));
    assert_eq!(parse_child(b"peak_bytes=not-measured\n"), Ok(None));
    for bad in [
        "",
        "peak_bytes=4096",
        "peak_bytes=0\n",
        "peak_bytes=\n",
        "peak_bytes=+1\n",
        "peak_bytes=-1\n",
        "peak_bytes=1 \n",
        "peak_bytes=99999999999999999999\n",
        "peak_bytes=1\npeak_bytes=2\n",
        "note\npeak_bytes=1\n",
        "peak_bytes=1\n\n",
    ] {
        assert!(parse_child(bad.as_bytes()).is_err(), "{bad:?}");
    }
}

#[test]
fn the_peak_of_the_kernel_and_never_zero() {
    let status = "Name:\tx\nVmPeak:\t 9999 kB\nVmHWM:\t    3248 kB\nVmRSS:\t 1 kB\n";
    assert_eq!(parse_vm_hwm(status), Some(3248 * 1024));
    for bad in ["", "VmRSS:\t 5 kB\n", "VmHWM:\t 0 kB\n", "VmHWM:\t 5 MB\n"] {
        assert_eq!(parse_vm_hwm(bad), None, "{bad:?}");
    }
}

#[cfg(target_os = "linux")]
#[test]
fn the_peak_is_that_of_the_child_alone() {
    // The parent touches more than the limit; none of it may show in the child.
    let large = vec![1_u8; 300 << 20];
    let peak = peak_memory(Path::new(PROGRAM), Variant::Keywords)
        .unwrap()
        .unwrap();
    assert_eq!(
        std::hint::black_box(&large)
            .iter()
            .step_by(4096)
            .map(|b| u64::from(*b))
            .sum::<u64>(),
        76_800
    );
    assert!(peak > 0 && peak < 100 << 20, "{peak}");
}

#[test]
fn a_child_that_fails_or_says_something_else_is_an_error() {
    for program in [
        "/bin/false",
        "/bin/echo",
        "/bin/true",
        "/nowhere/router-eval",
    ] {
        assert!(
            peak_memory(Path::new(program), Variant::Keywords).is_err(),
            "{program}"
        );
    }
    // A variant that is not built.
    assert!(peak_memory(Path::new(PROGRAM), Variant::B1).is_err());
}

#[test]
fn the_cpu_is_named_without_anything_that_breaks_the_report() {
    let named = "processor\t: 0\nmodel name\t: Example CPU @ 2.00GHz\n";
    assert_eq!(
        cpu_name(named, "x86_64", 2),
        "x86_64, 2 CPUs, Example CPU @ 2.00GHz"
    );
    let unnamed =
        "vendor_id\t: ExampleVendor\ncpu family\t: 6\nmodel\t\t: 191\nmodel name\t: unknown\n";
    assert_eq!(
        cpu_name(unnamed, "x86_64", 2),
        "x86_64, 2 CPUs, ExampleVendor family 6 model 191"
    );
    let arm = "CPU implementer\t: 0x41\nCPU part\t: 0xd0c\n";
    assert_eq!(
        cpu_name(arm, "aarch64", 4),
        "aarch64, 4 CPUs, implementer 0x41 part 0xd0c"
    );
    assert_eq!(
        cpu_name("", "aarch64", 1),
        "aarch64, 1 CPUs, name not known"
    );
    let odd = cpu_name("model name\t: a|b`c<!-- d\n", "x86_64", 1);
    assert_eq!(odd, "x86_64, 1 CPUs, abc!-- d");
}

/// The test binary is a debug build: D8 measures the release build, so no gate passes.
#[test]
fn a_debug_build_passes_no_gate() {
    for command in ["latency", "memory"] {
        let output = Command::new(PROGRAM).arg(command).output().unwrap();
        assert!(!output.status.success(), "{command}");
        let text = String::from_utf8(output.stdout).unwrap();
        assert!(
            text.contains("debug build") && text.ends_with(": FAIL\n"),
            "{text}"
        );
    }
}
