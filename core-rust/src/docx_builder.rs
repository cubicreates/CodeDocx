use crate::models::{DocBlock, DocumentRequest, StyleConfig};
use crate::syntax::render_code_card_png;
use base64::prelude::*;
use docx_rs::*;
use thiserror::Error;

#[derive(Error, Debug)]
pub enum DocxBuildError {
    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),
    #[error("Syntax rendering error: {0}")]
    Syntax(#[from] crate::syntax::SyntaxError),
    #[error("Base64 decode error: {0}")]
    Base64(#[from] base64::DecodeError),
    #[error("Docx generation error: {0}")]
    DocxGen(String),
}

/// Constructs a full ECMA-376 OpenXML (.docx) archive in memory from the DocumentRequest.
pub fn build_docx_document(req: &DocumentRequest) -> Result<Vec<u8>, DocxBuildError> {
    let style = &req.styling;
    let mut docx = Docx::new();

    // Configure page margins
    docx = docx.page_margin(
        PageMargin::new()
            .top(req.styling.page_margins.top as i32)
            .bottom(req.styling.page_margins.bottom as i32)
            .left(req.styling.page_margins.left as i32)
            .right(req.styling.page_margins.right as i32),
    );

    // 1. Document Title
    let title_run = Run::new()
        .add_text(&req.title)
        .size(48) // 24pt
        .bold()
        .color(&style.primary_color)
        .fonts(RunFonts::new().ascii(&style.font_family));

    docx = docx.add_paragraph(
        Paragraph::new()
            .align(AlignmentType::Center)
            .add_run(title_run),
    );

    // Subtitle if provided
    if let Some(sub) = &req.subtitle {
        let sub_run = Run::new()
            .add_text(sub)
            .size(28) // 14pt
            .italic()
            .color(&style.secondary_color)
            .fonts(RunFonts::new().ascii(&style.font_family));

        docx = docx.add_paragraph(
            Paragraph::new()
                .align(AlignmentType::Center)
                .add_run(sub_run),
        );
    }

    // Spacer
    docx = docx.add_paragraph(Paragraph::new());

    // 2. Metadata Block / Student Header Table
    if let Some(metadata) = &req.metadata {
        if !metadata.fields.is_empty() {
            let meta_table = build_metadata_table(&metadata.fields, style);
            docx = docx.add_table(meta_table);
            docx = docx.add_paragraph(Paragraph::new());
        }
    }

    // 3. Process Content Blocks
    for block in &req.blocks {
        match block {
            DocBlock::Header { title, subtitle } => {
                let h_run = Run::new()
                    .add_text(title)
                    .size(36)
                    .bold()
                    .color(&style.primary_color)
                    .fonts(RunFonts::new().ascii(&style.font_family));
                docx = docx.add_paragraph(Paragraph::new().add_run(h_run));

                if let Some(sub) = subtitle {
                    let s_run = Run::new()
                        .add_text(sub)
                        .size(24)
                        .italic()
                        .color(&style.secondary_color)
                        .fonts(RunFonts::new().ascii(&style.font_family));
                    docx = docx.add_paragraph(Paragraph::new().add_run(s_run));
                }
            }

            DocBlock::MetadataTable { fields } => {
                if !fields.is_empty() {
                    let table = build_metadata_table(fields, style);
                    docx = docx.add_table(table);
                    docx = docx.add_paragraph(Paragraph::new());
                }
            }

            DocBlock::Section { title, content } => {
                let sec_heading = Run::new()
                    .add_text(title)
                    .size(30) // 15pt
                    .bold()
                    .color(&style.primary_color)
                    .fonts(RunFonts::new().ascii(&style.font_family));

                docx = docx.add_paragraph(Paragraph::new().add_run(sec_heading));

                if let Some(text) = content {
                    let text_run = Run::new()
                        .add_text(text)
                        .size(22) // 11pt
                        .fonts(RunFonts::new().ascii(&style.font_family));
                    docx = docx.add_paragraph(Paragraph::new().add_run(text_run));
                }
                docx = docx.add_paragraph(Paragraph::new());
            }

            DocBlock::CodeSnapshot(code_block) => {
                let label = if let Some(fname) = &code_block.filename {
                    format!("Source Code: {}", fname)
                } else {
                    format!("Source Code ({})", code_block.language)
                };

                let heading_run = Run::new()
                    .add_text(label)
                    .size(26)
                    .bold()
                    .color(&style.primary_color)
                    .fonts(RunFonts::new().ascii(&style.font_family));
                docx = docx.add_paragraph(Paragraph::new().add_run(heading_run));

                let theme = code_block.theme.as_deref().unwrap_or(&style.code_theme);
                let png_bytes = render_code_card_png(
                    &code_block.code,
                    &code_block.language,
                    code_block.filename.as_deref(),
                    Some(theme),
                    code_block.window_chrome,
                    code_block.line_numbers,
                )?;

                let pic = Pic::new(&png_bytes);
                let image_run = Run::new().add_image(pic);
                docx = docx.add_paragraph(Paragraph::new().add_run(image_run));
                docx = docx.add_paragraph(Paragraph::new());
            }

            DocBlock::ExecutionOutput(out_block) => {
                let heading_run = Run::new()
                    .add_text("Execution Output & Console")
                    .size(26)
                    .bold()
                    .color(&style.primary_color)
                    .fonts(RunFonts::new().ascii(&style.font_family));
                docx = docx.add_paragraph(Paragraph::new().add_run(heading_run));

                let status_text = if out_block.exit_code == 0 {
                    let mut s = "✓ Success (Exit Code 0)".to_string();
                    if let Some(ms) = out_block.execution_time_ms {
                        s.push_str(&format!("  |  Duration: {} ms", ms));
                    }
                    s
                } else {
                    format!("✗ Failed (Exit Code {})", out_block.exit_code)
                };

                let status_color = if out_block.exit_code == 0 { "27AE60" } else { "E74C3C" };
                let status_run = Run::new()
                    .add_text(status_text)
                    .size(20)
                    .bold()
                    .color(status_color)
                    .fonts(RunFonts::new().ascii(&style.font_family));
                docx = docx.add_paragraph(Paragraph::new().add_run(status_run));

                let term_table = build_terminal_table(out_block, style);
                docx = docx.add_table(term_table);
                docx = docx.add_paragraph(Paragraph::new());
            }

            DocBlock::PlotGallery { images } => {
                let heading_run = Run::new()
                    .add_text("Generated Plots & Visualizations")
                    .size(26)
                    .bold()
                    .color(&style.primary_color)
                    .fonts(RunFonts::new().ascii(&style.font_family));
                docx = docx.add_paragraph(Paragraph::new().add_run(heading_run));

                for img in images {
                    let raw_bytes = BASE64_STANDARD.decode(&img.base64_png)?;
                    let pic = Pic::new(&raw_bytes);
                    let pic_run = Run::new().add_image(pic);
                    docx = docx.add_paragraph(
                        Paragraph::new()
                            .align(AlignmentType::Center)
                            .add_run(pic_run),
                    );

                    if let Some(caption) = &img.caption {
                        let cap_run = Run::new()
                            .add_text(format!("Figure: {}", caption))
                            .size(20)
                            .italic()
                            .color(&style.secondary_color)
                            .fonts(RunFonts::new().ascii(&style.font_family));
                        docx = docx.add_paragraph(
                            Paragraph::new()
                                .align(AlignmentType::Center)
                                .add_run(cap_run),
                        );
                    }
                    docx = docx.add_paragraph(Paragraph::new());
                }
            }

            DocBlock::Image(img) => {
                if let Some(title) = &img.title {
                    let h_run = Run::new()
                        .add_text(title)
                        .size(24)
                        .bold()
                        .color(&style.primary_color)
                        .fonts(RunFonts::new().ascii(&style.font_family));
                    docx = docx.add_paragraph(Paragraph::new().add_run(h_run));
                }

                let raw_bytes = BASE64_STANDARD.decode(&img.base64_png)?;
                let pic = Pic::new(&raw_bytes);
                let pic_run = Run::new().add_image(pic);
                docx = docx.add_paragraph(
                    Paragraph::new()
                        .align(AlignmentType::Center)
                        .add_run(pic_run),
                );

                if let Some(caption) = &img.caption {
                    let cap_run = Run::new()
                        .add_text(caption)
                        .size(20)
                        .italic()
                        .color(&style.secondary_color)
                        .fonts(RunFonts::new().ascii(&style.font_family));
                    docx = docx.add_paragraph(
                        Paragraph::new()
                            .align(AlignmentType::Center)
                            .add_run(cap_run),
                    );
                }
                docx = docx.add_paragraph(Paragraph::new());
            }

            DocBlock::Table(table_data) => {
                if let Some(title) = &table_data.title {
                    let h_run = Run::new()
                        .add_text(title)
                        .size(24)
                        .bold()
                        .color(&style.primary_color)
                        .fonts(RunFonts::new().ascii(&style.font_family));
                    docx = docx.add_paragraph(Paragraph::new().add_run(h_run));
                }

                let table = build_data_table(table_data, style);
                docx = docx.add_table(table);
                docx = docx.add_paragraph(Paragraph::new());
            }

            DocBlock::Markdown { content } => {
                for line in content.lines() {
                    let run = Run::new()
                        .add_text(line)
                        .size(22)
                        .fonts(RunFonts::new().ascii(&style.font_family));
                    docx = docx.add_paragraph(Paragraph::new().add_run(run));
                }
                docx = docx.add_paragraph(Paragraph::new());
            }
        }
    }

    // Generate in-memory byte buffer
    let mut buffer = Vec::new();
    docx.build()
        .pack(&mut std::io::Cursor::new(&mut buffer))
        .map_err(|e| DocxBuildError::DocxGen(format!("Docx pack error: {}", e)))?;

    Ok(buffer)
}

/// Constructs a clean, 2-column metadata table for student/assignment credentials.
fn build_metadata_table(
    fields: &std::collections::HashMap<String, String>,
    style: &StyleConfig,
) -> Table {
    let mut rows = Vec::new();

    let mut keys: Vec<&String> = fields.keys().collect();
    keys.sort();

    for key in keys {
        let val = &fields[key];
        let label = format_label(key);

        let cell_label = TableCell::new()
            .width(2600, WidthType::Dxa)
            .shading(Shading::new().fill("F2F4F8"))
            .add_paragraph(
                Paragraph::new().add_run(
                    Run::new()
                        .add_text(&label)
                        .size(20)
                        .bold()
                        .color(&style.primary_color)
                        .fonts(RunFonts::new().ascii(&style.font_family)),
                ),
            );

        let cell_val = TableCell::new()
            .width(6400, WidthType::Dxa)
            .shading(Shading::new().fill("FFFFFF"))
            .add_paragraph(
                Paragraph::new().add_run(
                    Run::new()
                        .add_text(val)
                        .size(20)
                        .color("2D3748")
                        .fonts(RunFonts::new().ascii(&style.font_family)),
                ),
            );

        rows.push(TableRow::new(vec![cell_label, cell_val]));
    }

    Table::new(rows)
}

/// Constructs a monospace dark-mode terminal output representation inside a table cell.
fn build_terminal_table(
    out: &crate::models::OutputBlock,
    style: &StyleConfig,
) -> Table {
    let mut content_paragraphs = Vec::new();

    let term_bg = "1E1E1E";
    let stdout_fg = "D4D4D4";
    let stderr_fg = "F44747";

    if out.stdout.is_empty() && out.stderr.is_empty() {
        content_paragraphs.push(
            Paragraph::new().add_run(
                Run::new()
                    .add_text("(No output produced)")
                    .size(18)
                    .italic()
                    .color("808080")
                    .fonts(RunFonts::new().ascii(&style.code_font_family)),
            ),
        );
    } else {
        for line in out.stdout.lines() {
            content_paragraphs.push(
                Paragraph::new().add_run(
                    Run::new()
                        .add_text(line)
                        .size(18)
                        .color(stdout_fg)
                        .fonts(RunFonts::new().ascii(&style.code_font_family)),
                ),
            );
        }

        for line in out.stderr.lines() {
            content_paragraphs.push(
                Paragraph::new().add_run(
                    Run::new()
                        .add_text(line)
                        .size(18)
                        .bold()
                        .color(stderr_fg)
                        .fonts(RunFonts::new().ascii(&style.code_font_family)),
                ),
            );
        }
    }

    let mut cell = TableCell::new()
        .width(9000, WidthType::Dxa)
        .shading(Shading::new().fill(term_bg));

    for p in content_paragraphs {
        cell = cell.add_paragraph(p);
    }

    Table::new(vec![TableRow::new(vec![cell])])
}

/// Constructs a formatted native Word table for DataFrames or tabular datasets.
fn build_data_table(
    table_data: &crate::models::TableBlock,
    style: &StyleConfig,
) -> Table {
    let mut rows = Vec::new();

    // Header Row
    if !table_data.headers.is_empty() {
        let mut header_cells = Vec::new();
        for h in &table_data.headers {
            let c = TableCell::new()
                .shading(Shading::new().fill(&style.primary_color))
                .add_paragraph(
                    Paragraph::new().add_run(
                        Run::new()
                            .add_text(h)
                            .size(20)
                            .bold()
                            .color("FFFFFF")
                            .fonts(RunFonts::new().ascii(&style.font_family)),
                    ),
                );
            header_cells.push(c);
        }
        rows.push(TableRow::new(header_cells));
    }

    // Data Rows with subtle alternating stripes
    for (row_idx, row) in table_data.rows.iter().enumerate() {
        let mut cells = Vec::new();
        let bg_fill = if row_idx % 2 == 1 { "F8FAFC" } else { "FFFFFF" };

        for val in row {
            let c = TableCell::new()
                .shading(Shading::new().fill(bg_fill))
                .add_paragraph(
                    Paragraph::new().add_run(
                        Run::new()
                            .add_text(val)
                            .size(19)
                            .color("333333")
                            .fonts(RunFonts::new().ascii(&style.font_family)),
                    ),
                );
            cells.push(c);
        }
        rows.push(TableRow::new(cells));
    }

    Table::new(rows)
}

fn format_label(s: &str) -> String {
    let mut res = String::new();
    let mut chars = s.chars().peekable();

    while let Some(c) = chars.next() {
        if res.is_empty() {
            res.push(c.to_ascii_uppercase());
        } else if c.is_uppercase() {
            res.push(' ');
            res.push(c);
        } else if c == '_' || c == '-' {
            res.push(' ');
        } else {
            res.push(c);
        }
    }
    res
}
