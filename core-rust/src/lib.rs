pub mod docx_builder;
pub mod models;
pub mod syntax;

pub use docx_builder::build_docx_document;
pub use models::*;
pub use syntax::render_code_card_png;

use std::error::Error;

/// Compiles a JSON string representing a DocumentRequest directly into a .docx byte vector.
pub fn compile_document_from_json(json_str: &str) -> Result<Vec<u8>, Box<dyn Error>> {
    let request: DocumentRequest = serde_json::from_str(json_str)?;
    let docx_bytes = build_docx_document(&request)?;
    Ok(docx_bytes)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::collections::HashMap;

    #[test]
    fn test_model_deserialization() {
        let json_data = r#"{
            "title": "Data Structures Assignment 1",
            "styling": {
                "fontFamily": "Calibri",
                "primaryColor": "003366",
                "codeTheme": "base16-ocean.dark"
            },
            "metadata": {
                "studentName": "Jane Doe",
                "rollNumber": "CS2026-001"
            },
            "blocks": [
                {
                    "type": "section",
                    "title": "Problem Statement",
                    "content": "Implement an AVL Tree with balance factor checks."
                }
            ]
        }"#;

        let req: Result<DocumentRequest, _> = serde_json::from_str(json_data);
        assert!(req.is_ok(), "Failed to deserialize document request");
        let unwrapped = req.unwrap();
        assert_eq!(unwrapped.title, "Data Structures Assignment 1");
    }

    #[test]
    fn test_svg_syntax_generation() {
        let sample_code = r#"#include <iostream>

int main() {
    std::cout << "Hello, CodeDocx!" << std::endl;
    return 0;
}"#;

        let res = render_code_card_png(
            sample_code,
            "cpp",
            Some("main.cpp"),
            Some("base16-ocean.dark"),
            true,
            true,
        );

        assert!(res.is_ok(), "Failed to render code card to PNG buffer");
        let png = res.unwrap();
        assert!(!png.is_empty());
        // PNG header check
        assert_eq!(&png[1..4], b"PNG");
    }

    #[test]
    fn test_full_docx_generation() {
        let mut meta = HashMap::new();
        meta.insert("studentName".to_string(), "Alice Smith".to_string());
        meta.insert("rollNumber".to_string(), "2026-CS-42".to_string());

        let req = DocumentRequest {
            title: "Operating Systems Lab".to_string(),
            subtitle: Some("Process Scheduling Simulator".to_string()),
            author: Some("Alice Smith".to_string()),
            styling: StyleConfig::default(),
            metadata: Some(MetadataBlock { fields: meta }),
            blocks: vec![
                DocBlock::Section {
                    title: "Aim".to_string(),
                    content: Some("Simulate Round Robin and Shortest Job First.".to_string()),
                },
                DocBlock::CodeSnapshot(CodeBlock {
                    code: "print('OS Scheduler')".to_string(),
                    language: "py".to_string(),
                    filename: Some("scheduler.py".to_string()),
                    line_numbers: true,
                    window_chrome: true,
                    theme: None,
                }),
                DocBlock::ExecutionOutput(OutputBlock {
                    stdout: "Scheduler started\nThread 1 executing...\nDone.\n".to_string(),
                    stderr: "".to_string(),
                    execution_time_ms: Some(125),
                    exit_code: 0,
                    theme: None,
                }),
            ],
        };

        let result = build_docx_document(&req);
        assert!(result.is_ok(), "Docx build failed");
        let bytes = result.unwrap();
        assert!(!bytes.is_empty());
        // PK zip header for docx
        assert_eq!(&bytes[0..2], b"PK");
    }
}
