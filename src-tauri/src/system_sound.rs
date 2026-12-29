use std::ffi::{c_char, c_void, CStr};
use std::io::{Read, Write};
use std::ptr::{null, null_mut, NonNull};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::mpsc::{sync_channel, Receiver, RecvTimeoutError, SyncSender};
use std::sync::Arc;
use std::time::{Duration, Instant};

use objc2::rc::{autoreleasepool, Allocated, Retained};
use objc2::runtime::{AnyClass, AnyObject, Sel};
use objc2::{msg_send, sel};
use objc2_foundation::{NSArray, NSDictionary, NSNumber, NSObject, NSString};

pub const FLAG: &str = "--system-sound";
pub const HELPER_ENV: &str = "FORMMD_SOUND_HELPER";

const RATE: f64 = 16000.0;
const PIECE: usize = 1600;
const CHECK: Duration = Duration::from_secs(1);

const SYSTEM: u32 = 1;
const GLOBAL: u32 = code(b"glob");
const DEFAULT_OUTPUT: u32 = code(b"dOut");
const DEVICE_UID: u32 = code(b"uid ");
const TAP_FORMAT: u32 = code(b"tfmt");
const FLOAT: u32 = 1;

const fn code(s: &[u8; 4]) -> u32 {
    u32::from_be_bytes(*s)
}

#[repr(C)]
struct Address {
    selector: u32,
    scope: u32,
    element: u32,
}

#[repr(C)]
#[derive(Clone, Copy, Default)]
struct Format {
    rate: f64,
    id: u32,
    flags: u32,
    bytes_per_packet: u32,
    frames_per_packet: u32,
    bytes_per_frame: u32,
    channels: u32,
    bits: u32,
    reserved: u32,
}

#[repr(C)]
struct Buffer {
    channels: u32,
    bytes: u32,
    data: *mut c_void,
}

#[repr(C)]
struct BufferList {
    count: u32,
    buffers: [Buffer; 1],
}

type IoProc = unsafe extern "C-unwind" fn(u32, *const c_void, *const BufferList, *const c_void, *mut BufferList, *const c_void, *mut c_void) -> i32;
type ProcId = *mut c_void;
type CreateTap = unsafe extern "C-unwind" fn(*const AnyObject, *mut u32) -> i32;
type DestroyTap = unsafe extern "C-unwind" fn(u32) -> i32;

#[link(name = "CoreAudio", kind = "framework")]
extern "C-unwind" {
    fn AudioObjectGetPropertyData(object: u32, address: *const Address, qualifier_size: u32, qualifier: *const c_void, size: *mut u32, data: *mut c_void) -> i32;
    fn AudioHardwareCreateAggregateDevice(description: *const c_void, device: *mut u32) -> i32;
    fn AudioHardwareDestroyAggregateDevice(device: u32) -> i32;
    fn AudioDeviceCreateIOProcID(device: u32, proc_: IoProc, client: *mut c_void, id: *mut ProcId) -> i32;
    fn AudioDeviceDestroyIOProcID(device: u32, id: ProcId) -> i32;
    fn AudioDeviceStart(device: u32, id: ProcId) -> i32;
    fn AudioDeviceStop(device: u32, id: ProcId) -> i32;
}

extern "C" {
    fn dlsym(handle: *mut c_void, name: *const c_char) -> *mut c_void;
}

fn symbol(name: &CStr) -> Option<NonNull<c_void>> {
    NonNull::new(unsafe { dlsym(-2isize as *mut c_void, name.as_ptr()) })
}

fn tap_calls() -> Option<(CreateTap, DestroyTap)> {
    let create = symbol(c"AudioHardwareCreateProcessTap")?;
    let destroy = symbol(c"AudioHardwareDestroyProcessTap")?;
    Some(unsafe { (std::mem::transmute::<*mut c_void, CreateTap>(create.as_ptr()), std::mem::transmute::<*mut c_void, DestroyTap>(destroy.as_ptr())) })
}

fn tap_class() -> Option<&'static AnyClass> {
    AnyClass::get(c"CATapDescription").filter(|c| c.instance_method(sel!(initMonoGlobalTapButExcludeProcesses:)).is_some())
}

pub fn available() -> bool {
    tap_calls().is_some() && tap_class().is_some()
}

fn read<T>(object: u32, selector: u32, value: &mut T) -> Result<(), String> {
    let address = Address { selector, scope: GLOBAL, element: 0 };
    let mut size = std::mem::size_of::<T>() as u32;
    let status = unsafe { AudioObjectGetPropertyData(object, &address, 0, null(), &mut size, (value as *mut T).cast()) };
    checked(status, "reading a sound device")
}

fn checked(status: i32, what: &str) -> Result<(), String> {
    if status == 0 {
        Ok(())
    } else {
        Err(format!("macOS refused {what} (error {status})"))
    }
}

fn output() -> Result<u32, String> {
    let mut id = 0u32;
    read(SYSTEM, DEFAULT_OUTPUT, &mut id)?;
    if id == 0 {
        return Err("this Mac has no sound output".to_string());
    }
    Ok(id)
}

struct Feed {
    out: SyncSender<Vec<i16>>,
    float: bool,
    step: f64,
    phase: f64,
    sum: f64,
    count: u32,
    piece: Vec<i16>,
}

impl Feed {
    fn sample(&mut self, v: f64) {
        self.sum += v;
        self.count += 1;
        self.phase += self.step;
        if self.phase < 1.0 {
            return;
        }
        self.phase -= 1.0;
        let x = (self.sum / f64::from(self.count)).clamp(-1.0, 1.0);
        self.sum = 0.0;
        self.count = 0;
        self.piece.push((x * 32767.0) as i16);
        if self.piece.len() >= PIECE {
            let full = std::mem::replace(&mut self.piece, Vec::with_capacity(PIECE));
            let _ = self.out.try_send(full);
        }
    }
}

unsafe extern "C-unwind" fn heard(_device: u32, _now: *const c_void, input: *const BufferList, _at: *const c_void, _output: *mut BufferList, _out_at: *const c_void, client: *mut c_void) -> i32 {
    let (Some(list), Some(feed)) = (input.as_ref(), client.cast::<Feed>().as_mut()) else {
        return 0;
    };
    if list.count == 0 {
        return 0;
    }
    let last = &*std::ptr::addr_of!(list.buffers).cast::<Buffer>().add(list.count as usize - 1);
    let channels = last.channels.max(1) as usize;
    if last.data.is_null() {
        return 0;
    }
    if feed.float {
        let all = std::slice::from_raw_parts(last.data.cast::<f32>(), last.bytes as usize / 4);
        for frame in all.chunks_exact(channels) {
            feed.sample(frame.iter().map(|v| f64::from(*v)).sum::<f64>() / channels as f64);
        }
    } else {
        let all = std::slice::from_raw_parts(last.data.cast::<i16>(), last.bytes as usize / 2);
        for frame in all.chunks_exact(channels) {
            feed.sample(frame.iter().map(|v| f64::from(*v) / 32768.0).sum::<f64>() / channels as f64);
        }
    }
    0
}

struct Capture {
    output: u32,
    tap: u32,
    destroy: DestroyTap,
    device: u32,
    proc_id: ProcId,
    feed: *mut Feed,
}

impl Capture {
    fn open(out: SyncSender<Vec<i16>>) -> Result<Capture, String> {
        let (create, destroy) = tap_calls().ok_or("recording the sound of a call needs macOS 14.4 or later")?;
        let class = tap_class().ok_or("recording the sound of a call needs macOS 14.4 or later")?;
        let output = output()?;
        let mut capture = Capture { output, tap: 0, destroy, device: 0, proc_id: null_mut(), feed: null_mut() };
        autoreleasepool(|_| capture.build(class, create, out))?;
        Ok(capture)
    }

    fn build(&mut self, class: &AnyClass, create: CreateTap, out: SyncSender<Vec<i16>>) -> Result<(), String> {
        let nobody = NSArray::<NSNumber>::new();
        let tap: Retained<AnyObject> = unsafe {
            let new: Allocated<AnyObject> = msg_send![class, alloc];
            msg_send![new, initMonoGlobalTapButExcludeProcesses: &*nobody]
        };
        let hide: Sel = sel!(setPrivate:);
        if class.instance_method(hide).is_some() {
            let _: () = unsafe { msg_send![&*tap, setPrivate: true] };
        }
        checked(unsafe { create(&*tap, &mut self.tap) }, "the sound of other apps. Allow form.md in System Settings, Privacy and Security, Screen and System Audio Recording")?;
        let id: Retained<AnyObject> = unsafe { msg_send![&*tap, UUID] };
        let tap_uid: Retained<NSString> = unsafe { msg_send![&*id, UUIDString] };

        let mut raw: *mut NSString = null_mut();
        read(self.output, DEVICE_UID, &mut raw)?;
        let output_uid = unsafe { Retained::from_raw(raw) }.ok_or("the sound output has no name")?;

        let mut format = Format::default();
        read(self.tap, TAP_FORMAT, &mut format)?;
        let float = format.flags & FLOAT != 0;
        if format.rate < RATE || format.bits != if float { 32 } else { 16 } {
            return Err("the sound output uses a format form.md cannot read".to_string());
        }

        let key = NSString::from_str;
        let yes = NSNumber::new_bool(true);
        let no = NSNumber::new_bool(false);
        let sub = NSDictionary::<NSString, NSObject>::from_slices(&[&*key("uid")], &[&*output_uid as &NSObject]);
        let tapped = NSDictionary::<NSString, NSObject>::from_slices(&[&*key("uid"), &*key("drift")], &[&*tap_uid as &NSObject, &*yes as &NSObject]);
        let subs = NSArray::from_retained_slice(&[sub]);
        let taps = NSArray::from_retained_slice(&[tapped]);
        let name = NSString::from_str("form.md call sound");
        let own = NSString::from_str(&format!("ai.nodemode.formmd.call.{}.{tap_uid}", std::process::id()));
        let description = NSDictionary::<NSString, NSObject>::from_slices(
            &[&*key("name"), &*key("uid"), &*key("master"), &*key("private"), &*key("stacked"), &*key("tapautostart"), &*key("subdevices"), &*key("taps")],
            &[&*name as &NSObject, &*own as &NSObject, &*output_uid as &NSObject, &*yes as &NSObject, &*no as &NSObject, &*yes as &NSObject, &*subs as &NSObject, &*taps as &NSObject],
        );
        checked(unsafe { AudioHardwareCreateAggregateDevice(Retained::as_ptr(&description).cast(), &mut self.device) }, "a device for the sound of the call")?;

        self.feed = Box::into_raw(Box::new(Feed { out, float, step: RATE / format.rate, phase: 0.0, sum: 0.0, count: 0, piece: Vec::with_capacity(PIECE) }));
        checked(unsafe { AudioDeviceCreateIOProcID(self.device, heard, self.feed.cast(), &mut self.proc_id) }, "listening to the call")?;
        checked(unsafe { AudioDeviceStart(self.device, self.proc_id) }, "listening to the call")
    }
}

impl Drop for Capture {
    fn drop(&mut self) {
        unsafe {
            if !self.proc_id.is_null() {
                AudioDeviceStop(self.device, self.proc_id);
                AudioDeviceDestroyIOProcID(self.device, self.proc_id);
            }
            if self.device != 0 {
                AudioHardwareDestroyAggregateDevice(self.device);
            }
            if self.tap != 0 {
                (self.destroy)(self.tap);
            }
            if !self.feed.is_null() {
                drop(Box::from_raw(self.feed));
            }
        }
    }
}

fn pump(out: SyncSender<Vec<i16>>, sound: Receiver<Vec<i16>>) -> Result<(), String> {
    let gone = Arc::new(AtomicBool::new(false));
    let seen = gone.clone();
    std::thread::spawn(move || {
        let mut rest = [0u8; 64];
        while matches!(std::io::stdin().read(&mut rest), Ok(n) if n > 0) {}
        seen.store(true, Ordering::SeqCst);
    });
    let mut capture = Some(Capture::open(out.clone())?);
    eprintln!("ready");
    let mut pipe = std::io::stdout().lock();
    let mut looked = Instant::now();
    while !gone.load(Ordering::SeqCst) {
        match sound.recv_timeout(Duration::from_millis(250)) {
            Ok(piece) => {
                let bytes: Vec<u8> = piece.iter().flat_map(|v| v.to_le_bytes()).collect();
                if pipe.write_all(&bytes).and_then(|()| pipe.flush()).is_err() {
                    break;
                }
            }
            Err(RecvTimeoutError::Timeout) => {}
            Err(RecvTimeoutError::Disconnected) => break,
        }
        if looked.elapsed() < CHECK {
            continue;
        }
        looked = Instant::now();
        if output().is_ok_and(|now| capture.as_ref().map_or(true, |c| c.output != now)) {
            drop(capture.take());
            capture = Capture::open(out.clone()).ok();
        }
    }
    Ok(())
}

pub fn run() -> i32 {
    let (out, sound) = sync_channel(64);
    match pump(out, sound) {
        Ok(()) => 0,
        Err(why) => {
            eprintln!("{why}");
            1
        }
    }
}
