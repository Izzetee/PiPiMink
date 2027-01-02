//! `router-eval`, see the library.

use std::io::Write;
use std::process::ExitCode;

use pipimink_router_eval::{Build, measure, run};

fn main() -> ExitCode {
    let arguments: Vec<String> = std::env::args().skip(1).collect();
    let result = std::env::current_dir()
        .map_err(|_| "no working directory".to_owned())
        .and_then(|directory| {
            let build = Build {
                release: !cfg!(debug_assertions),
                program: std::env::current_exe()
                    .map_err(|_| "the path of this program is not known".to_owned())?,
                runtime: measure::runtime,
            };
            run(&arguments, &directory, &build)
        });
    let written = match &result {
        Ok(output) => std::io::stdout().write_all(output.text.as_bytes()),
        Err(error) => writeln!(std::io::stderr(), "router-eval: {error}"),
    };
    if result.is_ok_and(|output| output.passed) && written.is_ok() {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}
