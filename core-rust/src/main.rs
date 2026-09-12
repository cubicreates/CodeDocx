use codedocx_core::compile_document_from_json;
use std::env;
use std::fs;
use std::io::{self, Read};
use std::process;

fn main() {
    let args: Vec<String> = env::args().collect();

    let (json_input, output_path) = match args.len() {
        // Mode 1: Pipe via stdin -> codedocx-core output.docx
        2 => {
            let mut buffer = String::new();
            if let Err(e) = io::stdin().read_to_string(&mut buffer) {
                eprintln!("Error reading stdin: {}", e);
                process::exit(1);
            }
            (buffer, args[1].clone())
        }
        // Mode 2: Input file and output file -> codedocx-core input.json output.docx
        3 => {
            let content = match fs::read_to_string(&args[1]) {
                Ok(c) => c,
                Err(e) => {
                    eprintln!("Error reading {}: {}", args[1], e);
                    process::exit(1);
                }
            };
            (content, args[2].clone())
        }
        _ => {
            eprintln!("Usage:");
            eprintln!("  codedocx-core <output.docx>             (reads JSON payload from stdin)");
            eprintln!("  codedocx-core <input.json> <output.docx>");
            process::exit(1);
        }
    };

    match compile_document_from_json(&json_input) {
        Ok(docx_bytes) => {
            if let Err(e) = fs::write(&output_path, docx_bytes) {
                eprintln!("Error writing {}: {}", output_path, e);
                process::exit(1);
            }
            println!("Successfully generated document: {}", output_path);
        }
        Err(e) => {
            eprintln!("Failed to compile document: {}", e);
            process::exit(1);
        }
    }
}
