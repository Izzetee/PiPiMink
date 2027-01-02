//! `router-eval`, see the library.

use std::io::Write;
use std::process::ExitCode;

fn main() -> ExitCode {
    let arguments: Vec<String> = std::env::args().skip(1).collect();
    let result = std::env::current_dir()
        .map_err(|_| "no working directory".to_owned())
        .and_then(|directory| pipimink_router_eval::run(&arguments, &directory));
    let written = match &result {
        Ok(text) => std::io::stdout().write_all(text.as_bytes()),
        Err(error) => writeln!(std::io::stderr(), "router-eval: {error}"),
    };
    if result.is_ok() && written.is_ok() {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}
