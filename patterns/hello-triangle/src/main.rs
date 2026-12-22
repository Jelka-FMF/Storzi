use anyhow::{Context, Result};
use serde::Deserialize;
use std::cmp::Ordering;
use std::fs::OpenOptions;
use std::io::{BufWriter, Write};
use std::process::ExitCode;
use std::time::Duration;
use std::{env, thread};

#[derive(Deserialize)]
struct Light {
    id: usize,
    x: f64,
    y: f64,
    z: f64,
}

fn main() -> ExitCode {
    match run() {
        Ok(_) => {
            eprintln!("Program finished!");
            return ExitCode::SUCCESS;
        }
        Err(x) => {
            eprintln!("{x}");
            return ExitCode::FAILURE;
        }
    }
}

fn run() -> Result<()> {
    let out_path = OpenOptions::new()
        .create(true)
        .append(true)
        .open("/tmp/jelka")
        .context("Unable to open `/tmp/jelka` for writing!")?;

    let in_path = env::var_os("JELKA_POSITIONS")
        .context("Environment variable `JELKA_POSITIONS` is unset!")?;

    let mut writer = BufWriter::new(out_path);

    let mut reader = csv::ReaderBuilder::new()
        .has_headers(false)
        .from_path(&in_path)
        .context(format!(
            "Unable to read from `{}`!",
            in_path.to_string_lossy()
        ))?;

    let lights = reader
        .deserialize()
        .enumerate()
        .map(|(i, x)| x.context(format!("Failed to parse light row {}", i + 1)))
        .collect::<Result<Vec<Light>>>()?;

    let x_coords: Vec<f64> = lights.iter().map(|e| e.x).collect();
    let y_coords: Vec<f64> = lights.iter().map(|e| e.y).collect();
    let z_coords: Vec<f64> = lights.iter().map(|e| e.z).collect();

    let max_x = *x_coords
        .iter()
        .max_by(|a, b| a.partial_cmp(b).unwrap_or(Ordering::Equal))
        .context("Couldnt find the largest ligth by `X`!")?;
    let max_y = *y_coords
        .iter()
        .max_by(|a, b| a.partial_cmp(b).unwrap_or(Ordering::Equal))
        .context("Couldnt find the largest ligth by `Y`!")?;
    let max_z = *z_coords
        .iter()
        .max_by(|a, b| a.partial_cmp(b).unwrap_or(Ordering::Equal))
        .context("Couldnt find the largest ligth by `Z`!")?;

    let min_x = *x_coords
        .iter()
        .min_by(|a, b| a.partial_cmp(b).unwrap_or(Ordering::Equal))
        .context("Couldnt find the smallest ligth by `X`!")?;
    let min_y = *y_coords
        .iter()
        .min_by(|a, b| a.partial_cmp(b).unwrap_or(Ordering::Equal))
        .context("Couldnt find the smallest ligth by `Y`!")?;
    let min_z = *z_coords
        .iter()
        .min_by(|a, b| a.partial_cmp(b).unwrap_or(Ordering::Equal))
        .context("Couldnt find the smallest ligth by `Z`!")?;

    let fps = 30;
    let frame_duration = Duration::from_secs_f64(1.0 / fps as f64);

    writer
        .get_ref()
        .set_len(0)
        .context("Unable to clear `/tmp/jelka`!")?;

    writeln!(
        writer,
        "#{{\"version\": 0, \"led_count\": {}, \"fps\": {}}}",
        lights.len(),
        fps
    )
    .context("Unable to print header!")?;

    writer.flush().context("Unable to flush!")?;

    let mut frame: u64 = 0;

    loop {
        write!(writer, "#").context("Unable to write a frame!")?;
        for light in &lights {
            let step = 0.05_f64; // radians per frame
            let angle = (frame as f64 * step) % std::f64::consts::TAU;

            let (sin, cos) = angle.sin_cos();
            let rx = light.x * cos - light.y * sin;
            let ry = light.x * sin + light.y * cos;
            let rz = light.z;

            let r = (((rx - min_x) / (max_x - min_x)).clamp(0.0, 1.0) * 255.0).round() as u8;
            let g = (((ry - min_y) / (max_y - min_y)).clamp(0.0, 1.0) * 255.0).round() as u8;
            let b = (((rz - min_z) / (max_z - min_z)).clamp(0.0, 1.0) * 255.0).round() as u8;

            let hex = format!("{r:02x}{g:02x}{b:02x}");
            write!(writer, "{}", hex).context("Unable to write a frame!")?;
        }
        writeln!(writer).context("Unable to write a frame!")?;
        writer.flush().context("Unable to flush!")?;
        frame += 1;
        thread::sleep(frame_duration);
    }
}
