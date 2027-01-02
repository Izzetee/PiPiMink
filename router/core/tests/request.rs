//! From the messages of a request to the decision input (design D4 point 4 of router-decision-api).

use pipimink_router_core::classify::{Category, Classifier, KeywordClassifier};
use pipimink_router_core::request::{DecisionInput, InputBuilder, MAX_INPUT_BYTES, Role};

use Role::{Other, System, User};

fn input(messages: &[(Role, &[&str])]) -> DecisionInput {
    let mut builder = InputBuilder::new();
    for (role, parts) in messages {
        builder.push(*role, *parts);
    }
    builder.finish()
}

#[test]
fn system_texts_then_the_last_user_message() {
    let got = input(&[
        (System, &["one", "two"]),
        (User, &["earlier"]),
        (Other, &["answer"]),
        (User, &["three", "four"]),
        (System, &["five"]),
    ]);
    assert_eq!(got.as_str(), "one\ntwo\nfive\nthree\nfour");
}

#[test]
fn without_a_system_message() {
    assert_eq!(input(&[(User, &["question"])]).as_str(), "question");
}

#[test]
fn without_a_user_message() {
    let got = input(&[(System, &["rules"]), (Other, &["answer"])]);
    assert_eq!(got.as_str(), "rules");
}

#[test]
fn without_any_text() {
    assert_eq!(input(&[]).as_str(), "");
    assert_eq!(input(&[(System, &[]), (User, &[])]).as_str(), "");
}

#[test]
fn a_message_without_text_parts_adds_no_line() {
    let got = input(&[(System, &[]), (User, &["question"])]);
    assert_eq!(got.as_str(), "question");
    let got = input(&[(System, &["rules"]), (User, &["earlier"]), (User, &[])]);
    assert_eq!(got.as_str(), "rules");
}

#[test]
fn an_empty_part_is_a_part() {
    let got = input(&[(System, &[""]), (User, &["a", "", "b"])]);
    assert_eq!(got.as_str(), "\na\n\nb");
}

#[test]
fn exactly_the_limit_is_kept() {
    let text = "a".repeat(MAX_INPUT_BYTES);
    assert_eq!(MAX_INPUT_BYTES, 16384);
    assert_eq!(input(&[(User, &[&text])]).as_str(), text);
    assert_eq!(input(&[(System, &[&text])]).as_str(), text);

    let system = "s".repeat(MAX_INPUT_BYTES - 3);
    let got = input(&[(System, &[&system]), (User, &["uv"])]);
    assert_eq!(got.as_str(), format!("{system}\nuv"));
}

#[test]
fn one_byte_over_the_limit_is_cut() {
    let text = "a".repeat(MAX_INPUT_BYTES);
    let longer = format!("{text}b");
    assert_eq!(input(&[(User, &[&longer])]).as_str(), text);
    assert_eq!(input(&[(System, &[&longer])]).as_str(), text);
    assert_eq!(input(&[(System, &[&text]), (User, &["b"])]).as_str(), text);

    let system = "s".repeat(MAX_INPUT_BYTES - 1);
    let got = input(&[(System, &[&system]), (User, &["uv"])]);
    assert_eq!(got.as_str(), format!("{system}\n"));
}

#[test]
fn a_cut_does_not_split_a_character() {
    for c in ["ä", "€", "🦀"] {
        for room in 1..c.len() {
            let head = "a".repeat(MAX_INPUT_BYTES - room);
            let text = format!("{head}{c}tail");
            assert_eq!(input(&[(User, &[&text])]).as_str(), head);
            assert_eq!(input(&[(System, &[&text])]).as_str(), head);
        }
    }
}

/// The input is a prefix of the joined text: nothing after the cut character moves up into the room left.
#[test]
fn nothing_follows_a_cut() {
    let head = "a".repeat(MAX_INPUT_BYTES - 2);
    let cut = format!("{head}€");
    let got = input(&[(System, &[&cut, "b"]), (User, &["c"])]);
    assert_eq!(got.as_str(), head);
    assert_eq!(input(&[(User, &[&cut, "b"])]).as_str(), head);
}

#[test]
fn a_later_user_message_replaces_a_cut_one() {
    let long = "a".repeat(MAX_INPUT_BYTES + 1);
    let got = input(&[(User, &[&long]), (User, &["short", "text"])]);
    assert_eq!(got.as_str(), "short\ntext");
}

#[test]
fn only_the_last_user_message_counts() {
    let got = input(&[
        (User, &["Write a poem"]),
        (Other, &["Roses are red"]),
        (User, &["Debug this stack trace"]),
    ]);
    assert_eq!(KeywordClassifier.classify(got.as_str()), Category::Coding);
}

#[test]
fn the_text_part_of_the_content_parts_case() {
    let got = input(&[(User, &["refactor this golang function"])]);
    assert_eq!(KeywordClassifier.classify(got.as_str()), Category::Coding);
}

#[test]
fn debug_shows_no_text() {
    let got = input(&[(User, &["ZQX-MARKER-17"])]);
    assert_eq!(format!("{got:?}"), "DecisionInput(13 bytes)");
}
