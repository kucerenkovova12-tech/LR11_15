//! Небольшой HTTP-сервис без внешних крейтов: GET /ping, /health, /info.
//! Запуск с аргументом `probe` — проверка здоровья для HEALTHCHECK
//! (в slim-образе нет ни curl, ни wget).
use std::env;
use std::io::{BufRead, BufReader, Read, Write};
use std::net::{TcpListener, TcpStream};
use std::process::ExitCode;
use std::thread;
use std::time::Duration;

const DEFAULT_PORT: u16 = 8093;
const IO_TIMEOUT: Duration = Duration::from_secs(3);

struct Reply {
    code: u16,
    body: String,
}

impl Reply {
    fn json(code: u16, body: impl Into<String>) -> Self {
        Reply { code, body: body.into() }
    }

    fn reason(&self) -> &'static str {
        match self.code {
            200 => "OK",
            405 => "Method Not Allowed",
            _ => "Not Found",
        }
    }

    fn to_bytes(&self) -> Vec<u8> {
        format!(
            "HTTP/1.1 {} {}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
            self.code,
            self.reason(),
            self.body.len(),
            self.body
        )
        .into_bytes()
    }
}

fn listen_port() -> u16 {
    match env::var("PORT") {
        Ok(v) => v.parse().unwrap_or(DEFAULT_PORT),
        Err(_) => DEFAULT_PORT,
    }
}

fn dispatch(method: &str, path: &str) -> Reply {
    if method != "GET" {
        return Reply::json(405, r#"{"error":"only GET"}"#);
    }
    match path {
        "/ping" => Reply::json(200, r#"{"message":"pong"}"#),
        "/health" => Reply::json(200, r#"{"status":"ok"}"#),
        "/info" => {
            let greeting = env::var("GREETING").unwrap_or_else(|_| String::from("hello"));
            Reply::json(200, format!(r#"{{"service":"rust","greeting":"{greeting}"}}"#))
        }
        _ => Reply::json(404, r#"{"error":"not found"}"#),
    }
}

fn serve(stream: TcpStream) {
    let _ = stream.set_read_timeout(Some(IO_TIMEOUT));
    let mut first_line = String::new();
    if BufReader::new(&stream).read_line(&mut first_line).is_err() {
        return;
    }
    let mut parts = first_line.split_whitespace();
    let (method, path) = (parts.next().unwrap_or(""), parts.next().unwrap_or("/"));
    let reply = dispatch(method, path);
    let mut out = &stream;
    let _ = out.write_all(&reply.to_bytes());
}

fn probe() -> ExitCode {
    let healthy = (|| -> std::io::Result<bool> {
        let mut conn = TcpStream::connect(("127.0.0.1", listen_port()))?;
        conn.set_read_timeout(Some(IO_TIMEOUT))?;
        conn.write_all(b"GET /health HTTP/1.1\r\nHost: localhost\r\n\r\n")?;
        let mut answer = String::new();
        conn.read_to_string(&mut answer)?;
        Ok(answer.starts_with("HTTP/1.1 200"))
    })();
    if matches!(healthy, Ok(true)) {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}

fn main() -> ExitCode {
    if env::args().any(|a| a == "probe") {
        return probe();
    }
    let port = listen_port();
    let listener = match TcpListener::bind(("0.0.0.0", port)) {
        Ok(l) => l,
        Err(e) => {
            eprintln!("не удалось занять порт {port}: {e}");
            return ExitCode::FAILURE;
        }
    };
    eprintln!("rust-service: порт {port}");
    for conn in listener.incoming().flatten() {
        thread::spawn(move || serve(conn));
    }
    ExitCode::SUCCESS
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn known_paths() {
        for path in ["/ping", "/health", "/info"] {
            assert_eq!(dispatch("GET", path).code, 200, "{path}");
        }
    }

    #[test]
    fn unknown_path_and_method() {
        assert_eq!(dispatch("GET", "/missing").code, 404);
        assert_eq!(dispatch("POST", "/ping").code, 405);
    }

    #[test]
    fn response_has_length() {
        let raw = String::from_utf8(Reply::json(200, "{}").to_bytes()).unwrap();
        assert!(raw.starts_with("HTTP/1.1 200 OK\r\n"));
        assert!(raw.contains("Content-Length: 2\r\n"));
    }
}
