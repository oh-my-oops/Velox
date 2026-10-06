// The computer's default sound output, which the webview plays through. The
// music player keeps sound settings for each one (the speakers, headphones,
// a USB DAC…), as the Android app does.

use serde::Serialize;
use std::sync::Mutex;
use std::time::Duration;
use tauri::{AppHandle, Emitter};

const POLL: Duration = Duration::from_secs(2);

#[derive(Clone, Debug, PartialEq, Serialize)]
pub struct AudioOutput {
    key: String,  // tells outputs apart
    name: String, // as the system shows it
}

static CURRENT: Mutex<Option<AudioOutput>> = Mutex::new(None);

// None until the output is known, or where it can't be read.
#[tauri::command]
pub fn audio_output() -> Option<AudioOutput> {
    CURRENT.lock().unwrap().clone()
}

// Reads the output every few seconds, telling the webview ("audio-output")
// when it changes.
pub fn watch(app: AppHandle) {
    std::thread::spawn(move || {
        #[cfg(target_os = "windows")]
        unsafe {
            use windows::Win32::System::Com::{CoInitializeEx, COINIT_MULTITHREADED};
            let _ = CoInitializeEx(None, COINIT_MULTITHREADED);
        }
        loop {
            let output = current();
            let changed = {
                let mut last = CURRENT.lock().unwrap();
                let changed = *last != output;
                *last = output.clone();
                changed
            };
            if changed {
                let _ = app.emit("audio-output", output);
            }
            std::thread::sleep(POLL);
        }
    });
}

#[cfg(target_os = "linux")]
use linux::current;
#[cfg(target_os = "macos")]
use mac::current;
#[cfg(target_os = "windows")]
use win::current;

#[cfg(not(any(target_os = "linux", target_os = "macos", target_os = "windows")))]
fn current() -> Option<AudioOutput> {
    None
}

// PulseAudio, or PipeWire through its PulseAudio server.
#[cfg(target_os = "linux")]
mod linux {
    use super::AudioOutput;
    use std::process::Command;

    pub fn current() -> Option<AudioOutput> {
        let info = pactl(&["info"])?;
        let sink = info
            .lines()
            .find_map(|l| l.strip_prefix("Default Sink: "))?
            .trim()
            .to_string();
        sink_output(&pactl(&["list", "sinks"])?, &sink)
    }

    fn pactl(args: &[&str]) -> Option<String> {
        let out = Command::new("pactl")
            .args(args)
            .env("LC_ALL", "C")
            .output()
            .ok()?;
        out.status
            .success()
            .then(|| String::from_utf8_lossy(&out.stdout).into_owned())
    }

    // The sink called `name` in `pactl list sinks`. The port in use tells the
    // speakers and the headphone jack of one sound card apart.
    pub(super) fn sink_output(list: &str, name: &str) -> Option<AudioOutput> {
        let block = list
            .split("Sink #")
            .find(|b| b.lines().any(|l| l.trim() == format!("Name: {name}")))?;
        let field = |key: &str| {
            block
                .lines()
                .find_map(|l| l.strip_prefix('\t')?.strip_prefix(key))
                .map(str::trim)
        };
        let description = field("Description: ").unwrap_or(name).to_string();
        let Some(port) = field("Active Port: ") else {
            return Some(AudioOutput {
                key: name.to_string(),
                name: description,
            });
        };
        // "\t\t<port>: <description> (type: …, priority: …)" below "\tPorts:".
        let ports: Vec<(&str, &str)> = block
            .lines()
            .skip_while(|l| *l != "\tPorts:")
            .skip(1)
            .take_while(|l| l.starts_with("\t\t"))
            .filter_map(|l| {
                let (id, rest) = l.trim().split_once(": ")?;
                let end = rest
                    .find(" (type: ")
                    .or_else(|| rest.find(" (priority: "))
                    .unwrap_or(rest.len());
                Some((id, &rest[..end]))
            })
            .collect();
        let name_of_port = ports.iter().find(|(id, _)| *id == port).map(|p| p.1);
        let label = match name_of_port {
            Some(port_name) if ports.len() > 1 => format!("{port_name} ({description})"),
            _ => description,
        };
        Some(AudioOutput {
            key: format!("{name}#{port}"),
            name: label,
        })
    }

    #[cfg(test)]
    mod tests {
        use super::*;

        const SINKS: &str = "Sink #50
\tState: SUSPENDED
\tName: alsa_output.pci-0000_00_1f.3.analog-stereo
\tDescription: Built-in Audio Analog Stereo
\tDriver: PipeWire
\tProperties:
\t\tdevice.description = \"Built-in Audio\"
\t\talsa.card_name = \"HDA Intel PCH\"
\tPorts:
\t\tanalog-output-speaker: Speakers (type: Speaker, priority: 10000, availability group: Legacy 3, not available)
\t\tanalog-output-headphones: Headphones (type: Headphones, priority: 9900, availability group: Legacy 2, available)
\tActive Port: analog-output-headphones
\tFormats:
\t\tpcm

Sink #51
\tState: RUNNING
\tName: alsa_output.pci-0000_00_1f.3.iec958-stereo
\tDescription: Built-in Audio Digital Stereo (IEC958)
\tPorts:
\t\tiec958-stereo-output: Digital Output (S/PDIF) (type: SPDIF, priority: 0, availability unknown)
\tActive Port: iec958-stereo-output

Sink #52
\tName: e2e
\tDescription: e2e
\tDriver: PipeWire
";

        fn output(key: &str, name: &str) -> Option<AudioOutput> {
            Some(AudioOutput {
                key: key.into(),
                name: name.into(),
            })
        }

        #[test]
        fn names_the_port_of_a_card_with_several() {
            assert_eq!(
                sink_output(SINKS, "alsa_output.pci-0000_00_1f.3.analog-stereo"),
                output(
                    "alsa_output.pci-0000_00_1f.3.analog-stereo#analog-output-headphones",
                    "Headphones (Built-in Audio Analog Stereo)"
                )
            );
        }

        #[test]
        fn names_the_card_with_one_port() {
            assert_eq!(
                sink_output(SINKS, "alsa_output.pci-0000_00_1f.3.iec958-stereo"),
                output(
                    "alsa_output.pci-0000_00_1f.3.iec958-stereo#iec958-stereo-output",
                    "Built-in Audio Digital Stereo (IEC958)"
                )
            );
        }

        #[test]
        fn sink_without_ports() {
            assert_eq!(sink_output(SINKS, "e2e"), output("e2e", "e2e"));
            assert_eq!(sink_output(SINKS, "gone"), None);
        }

        #[test]
        fn older_pulseaudio_ports() {
            let list = "Sink #0
\tName: card
\tDescription: Card
\tPorts:
\t\tanalog-output-speaker: Speakers (priority: 10000, not available)
\t\tanalog-output-headphones: Headphones (priority: 9000)
\tActive Port: analog-output-speaker
";
            assert_eq!(
                sink_output(list, "card"),
                output("card#analog-output-speaker", "Speakers (Card)")
            );
        }
    }
}

// CoreAudio: the default output device, and its data source where it has
// one (older Macs switch one device between the speakers and the headphone
// jack).
#[cfg(target_os = "macos")]
mod mac {
    use super::AudioOutput;
    use core_foundation::base::TCFType;
    use core_foundation::string::{CFString, CFStringRef};
    use std::ffi::c_void;
    use std::mem::size_of;
    use std::ptr;

    #[repr(C)]
    struct PropertyAddress {
        selector: u32,
        scope: u32,
        element: u32,
    }

    #[repr(C)]
    struct ValueTranslation {
        input: *mut c_void,
        input_size: u32,
        output: *mut c_void,
        output_size: u32,
    }

    #[link(name = "CoreAudio", kind = "framework")]
    extern "C" {
        fn AudioObjectGetPropertyData(
            object: u32,
            address: *const PropertyAddress,
            qualifier_size: u32,
            qualifier: *const c_void,
            size: *mut u32,
            data: *mut c_void,
        ) -> i32;
    }

    const fn code(s: &[u8; 4]) -> u32 {
        u32::from_be_bytes(*s)
    }

    const SYSTEM_OBJECT: u32 = 1;
    const GLOBAL: u32 = code(b"glob");
    const OUTPUT: u32 = code(b"outp");
    const DEFAULT_OUTPUT_DEVICE: u32 = code(b"dOut");
    const DEVICE_UID: u32 = code(b"uid ");
    const NAME: u32 = code(b"lnam");
    const DATA_SOURCE: u32 = code(b"ssrc");
    const DATA_SOURCE_NAME: u32 = code(b"lscn");

    unsafe fn get<T>(object: u32, selector: u32, scope: u32, value: &mut T) -> bool {
        let address = PropertyAddress {
            selector,
            scope,
            element: 0,
        };
        let mut size = size_of::<T>() as u32;
        let data = value as *mut T as *mut c_void;
        AudioObjectGetPropertyData(object, &address, 0, ptr::null(), &mut size, data) == 0
    }

    // CoreAudio hands over the strings it returns.
    unsafe fn string(s: CFStringRef) -> Option<String> {
        (!s.is_null()).then(|| CFString::wrap_under_create_rule(s).to_string())
    }

    pub fn current() -> Option<AudioOutput> {
        unsafe {
            let mut device: u32 = 0;
            if !get(SYSTEM_OBJECT, DEFAULT_OUTPUT_DEVICE, GLOBAL, &mut device) || device == 0 {
                return None;
            }
            let mut uid: CFStringRef = ptr::null();
            if !get(device, DEVICE_UID, GLOBAL, &mut uid) {
                return None;
            }
            let uid = string(uid)?;
            let mut name: CFStringRef = ptr::null();
            let name = match get(device, NAME, GLOBAL, &mut name) {
                true => string(name).unwrap_or_default(),
                false => String::new(),
            };
            let mut source: u32 = 0;
            if !get(device, DATA_SOURCE, OUTPUT, &mut source) {
                return Some(AudioOutput { key: uid, name });
            }
            let mut source_name: CFStringRef = ptr::null();
            let mut translation = ValueTranslation {
                input: &mut source as *mut u32 as *mut c_void,
                input_size: size_of::<u32>() as u32,
                output: &mut source_name as *mut CFStringRef as *mut c_void,
                output_size: size_of::<CFStringRef>() as u32,
            };
            let source_name = match get(device, DATA_SOURCE_NAME, OUTPUT, &mut translation) {
                true => string(source_name),
                false => None,
            };
            Some(AudioOutput {
                key: format!("{uid}#{source}"),
                name: source_name.unwrap_or(name),
            })
        }
    }
}

// The default endpoint for media (Core Audio's MMDevice API). The thread
// reading it has COM initialized.
#[cfg(target_os = "windows")]
mod win {
    use super::AudioOutput;
    use windows::Win32::Devices::FunctionDiscovery::PKEY_Device_FriendlyName;
    use windows::Win32::Media::Audio::{
        eConsole, eRender, IMMDeviceEnumerator, MMDeviceEnumerator,
    };
    use windows::Win32::System::Com::StructuredStorage::{
        PropVariantClear, PropVariantToStringAlloc,
    };
    use windows::Win32::System::Com::{CoCreateInstance, CoTaskMemFree, CLSCTX_ALL, STGM_READ};

    pub fn current() -> Option<AudioOutput> {
        unsafe {
            let enumerator: IMMDeviceEnumerator =
                CoCreateInstance(&MMDeviceEnumerator, None, CLSCTX_ALL).ok()?;
            let device = enumerator.GetDefaultAudioEndpoint(eRender, eConsole).ok()?;
            let id = device.GetId().ok()?;
            let key = id.to_string().ok();
            CoTaskMemFree(Some(id.0 as *const _));
            let mut value = device
                .OpenPropertyStore(STGM_READ)
                .ok()?
                .GetValue(&PKEY_Device_FriendlyName)
                .ok()?;
            let name = PropVariantToStringAlloc(&value).ok().and_then(|s| {
                let name = s.to_string().ok();
                CoTaskMemFree(Some(s.0 as *const _));
                name
            });
            let _ = PropVariantClear(&mut value);
            Some(AudioOutput {
                key: key?,
                name: name.unwrap_or_default(),
            })
        }
    }
}
