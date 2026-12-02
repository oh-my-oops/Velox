// Finds Velox servers on the local network for the sign-in screen. It asks
// every address of this computer's local subnets for /api/health on PORTS, as
// the Android app does (LanServerScanner.kt).

use serde::Serialize;
use std::io::Read;
use std::net::Ipv4Addr;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::Mutex;
use std::time::Duration;

// The ports a Velox server usually listens on: the app's default, Docker's, and the binary's.
const PORTS: [u16; 3] = [8098, 8096, 8080];
const PARALLEL_PROBES: usize = 256;
const CONNECT_TIMEOUT: Duration = Duration::from_millis(500);
const READ_TIMEOUT: Duration = Duration::from_millis(1000);
const MAX_HEALTH_BYTES: u64 = 4096;

// Interfaces of containers and virtual machines on this computer: no other
// computer is on their subnets, and each subnet adds seconds to the scan.
const VIRTUAL_INTERFACES: [&str; 13] = [
    "docker",
    "br-",
    "veth",
    "virbr",
    "lxdbr",
    "incusbr",
    "podman",
    "cni",
    "vmnet",
    "vboxnet",
    "vEthernet",
    "VirtualBox",
    "VMware",
];

#[derive(Debug, PartialEq, Serialize)]
pub struct Server {
    url: String,             // without /api: http://192.168.1.10:8098
    version: Option<String>, // None for servers older than 0.2.1
}

// The servers found, in address order. Takes a few seconds.
#[tauri::command]
pub async fn scan_lan_servers() -> Vec<Server> {
    tauri::async_runtime::spawn_blocking(scan)
        .await
        .unwrap_or_default()
}

fn scan() -> Vec<Server> {
    let mut hosts: Vec<Ipv4Addr> = local_subnets()
        .into_iter()
        .flat_map(|(ip, prefix)| subnet_hosts(ip, prefix))
        .collect();
    hosts.sort();
    hosts.dedup();
    let targets: Vec<(Ipv4Addr, u16)> = hosts
        .iter()
        .flat_map(|&host| PORTS.map(|port| (host, port)))
        .collect();

    let agent = ureq::AgentBuilder::new()
        .timeout_connect(CONNECT_TIMEOUT)
        .timeout_read(READ_TIMEOUT)
        .redirects(0)
        .build();
    let next = AtomicUsize::new(0);
    let found = Mutex::new(Vec::new());
    std::thread::scope(|s| {
        for _ in 0..PARALLEL_PROBES.min(targets.len()) {
            s.spawn(|| loop {
                let i = next.fetch_add(1, Ordering::Relaxed);
                let Some(&(host, port)) = targets.get(i) else {
                    break;
                };
                if let Some(server) = probe(&agent, host, port) {
                    found.lock().unwrap().push((i, server));
                }
            });
        }
    });

    let mut found = found.into_inner().unwrap();
    found.sort_by_key(|(i, _)| *i);
    found.into_iter().map(|(_, server)| server).collect()
}

fn probe(agent: &ureq::Agent, host: Ipv4Addr, port: u16) -> Option<Server> {
    let url = format!("http://{host}:{port}");
    let response = agent.get(&format!("{url}/api/health")).call().ok()?;
    let mut body = String::new();
    response
        .into_reader()
        .take(MAX_HEALTH_BYTES)
        .read_to_string(&mut body)
        .ok()?;
    velox_server(url, &body)
}

// This computer's private IPv4 subnets, without VPNs and the subnets of
// containers and virtual machines.
fn local_subnets() -> Vec<(Ipv4Addr, u8)> {
    let Ok(interfaces) = if_addrs::get_if_addrs() else {
        return Vec::new();
    };
    interfaces
        .into_iter()
        .filter(|i| {
            i.is_oper_up()
                && !i.is_p2p()
                && !VIRTUAL_INTERFACES.iter().any(|v| i.name.starts_with(v))
        })
        .filter_map(|i| match i.addr {
            if_addrs::IfAddr::V4(a) if a.ip.is_private() => Some((a.ip, a.prefixlen)),
            _ => None,
        })
        .collect()
}

// The host addresses of the subnet ip/prefix. A subnet bigger than a /24 is
// cut down to the /24 around ip, so a scan asks at most 254 hosts.
fn subnet_hosts(ip: Ipv4Addr, prefix: u8) -> Vec<Ipv4Addr> {
    let bits = prefix.max(24);
    if bits > 30 {
        return Vec::new();
    }
    let network = u32::from(ip) & (u32::MAX << (32 - bits));
    (1..(1u32 << (32 - bits)) - 1)
        .map(|offset| Ipv4Addr::from(network + offset))
        .collect()
}

// The server at url if body, its /api/health answer, comes from Velox:
// {"status":"ok","product":"velox","version":"…"}, or just {"status":"ok"}
// from servers older than 0.2.1.
fn velox_server(url: String, body: &str) -> Option<Server> {
    let json: serde_json::Map<String, serde_json::Value> = serde_json::from_str(body).ok()?;
    if json.get("status")?.as_str()? != "ok" {
        return None;
    }
    match json.get("product").and_then(|p| p.as_str()) {
        Some("velox") => Some(Server {
            url,
            version: json
                .get("version")
                .and_then(|v| v.as_str())
                .map(String::from),
        }),
        None if json.len() == 1 => Some(Server { url, version: None }),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn ip(text: &str) -> Ipv4Addr {
        text.parse().unwrap()
    }

    #[test]
    fn a_24_without_the_network_and_broadcast_addresses() {
        let hosts = subnet_hosts(ip("192.168.98.193"), 24);
        assert_eq!(hosts.len(), 254);
        assert_eq!(hosts[0], ip("192.168.98.1"));
        assert_eq!(hosts[253], ip("192.168.98.254"));
    }

    #[test]
    fn a_bigger_subnet_is_cut_down_to_the_24_around_the_address() {
        let hosts = subnet_hosts(ip("10.20.30.40"), 16);
        assert_eq!(hosts.len(), 254);
        assert_eq!(hosts[0], ip("10.20.30.1"));
        assert_eq!(hosts[253], ip("10.20.30.254"));
    }

    #[test]
    fn a_smaller_subnet_is_kept() {
        let hosts: Vec<String> = subnet_hosts(ip("172.16.5.130"), 29)
            .iter()
            .map(|h| h.to_string())
            .collect();
        assert_eq!(
            hosts,
            [
                "172.16.5.129",
                "172.16.5.130",
                "172.16.5.131",
                "172.16.5.132",
                "172.16.5.133",
                "172.16.5.134"
            ]
        );
    }

    #[test]
    fn point_to_point_addresses_are_skipped() {
        assert!(subnet_hosts(ip("10.0.0.7"), 31).is_empty());
        assert!(subnet_hosts(ip("10.0.0.7"), 32).is_empty());
    }

    #[test]
    fn a_velox_health_check() {
        assert_eq!(
            velox_server(
                "http://192.168.98.98:8098".into(),
                r#"{"status":"ok","product":"velox","version":"0.2.1"}"#
            ),
            Some(Server {
                url: "http://192.168.98.98:8098".into(),
                version: Some("0.2.1".into())
            })
        );
    }

    #[test]
    fn an_older_servers_health_check() {
        assert_eq!(
            velox_server("http://10.0.0.2:8098".into(), r#"{"status":"ok"}"#),
            Some(Server {
                url: "http://10.0.0.2:8098".into(),
                version: None
            })
        );
    }

    #[test]
    fn other_servers_are_ignored() {
        for body in [
            r#"{"status":"ok","product":"jellyfin"}"#,
            r#"{"status":"ok","uptime":12}"#,
            r#"{"status":"down","product":"velox"}"#,
            r#"["status","ok"]"#,
            "Healthy",
            "",
        ] {
            assert_eq!(
                velox_server("http://192.168.98.98:8096".into(), body),
                None,
                "{body}"
            );
        }
    }
}
