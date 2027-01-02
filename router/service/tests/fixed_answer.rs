// A test file: clippy.toml exempts only `#[test]` functions, not their helpers.
#![allow(clippy::unwrap_used)]

use std::io::{Read, Write};
use std::net::{SocketAddr, TcpListener, TcpStream};
use std::time::Duration;

fn start() -> SocketAddr {
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    listener.set_nonblocking(true).unwrap();
    let address = listener.local_addr().unwrap();
    std::thread::spawn(move || {
        let runtime = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()
            .unwrap();
        runtime.block_on(async {
            let listener = tokio::net::TcpListener::from_std(listener).unwrap();
            pipimink_router::serve(listener).await;
        });
    });
    address
}

#[test]
fn answers_one_fixed_json() {
    let address = start();
    for request in [
        "POST /v1/route HTTP/1.1\r\nHost: router\r\nContent-Length: 2\r\nConnection: close\r\n\r\n{}",
        "GET /other HTTP/1.1\r\nHost: router\r\nConnection: close\r\n\r\n",
    ] {
        let mut stream = TcpStream::connect(address).unwrap();
        stream
            .set_read_timeout(Some(Duration::from_secs(5)))
            .unwrap();
        stream.write_all(request.as_bytes()).unwrap();
        let mut answer = String::new();
        stream.read_to_string(&mut answer).unwrap();

        assert!(
            answer.starts_with("HTTP/1.1 503 Service Unavailable\r\n"),
            "{answer}"
        );
        assert!(
            answer.contains("content-type: application/json\r\n"),
            "{answer}"
        );
        assert!(
            answer.ends_with("\r\n\r\n{\"error\":\"no_snapshot\"}"),
            "{answer}"
        );
    }
}
