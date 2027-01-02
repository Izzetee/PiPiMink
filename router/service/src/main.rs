use std::process::ExitCode;

use tokio::net::TcpListener;

// Loopback only: the service checks no token yet.
const LISTEN: &str = "127.0.0.1:8090";

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("pipimink-router: {error}");
            ExitCode::FAILURE
        }
    }
}

fn run() -> std::io::Result<()> {
    let runtime = tokio::runtime::Builder::new_current_thread()
        .enable_io()
        .enable_time()
        .build()?;
    runtime.block_on(async {
        let listener = TcpListener::bind(LISTEN).await?;
        pipimink_router::serve(listener).await;
        Ok(())
    })
}
