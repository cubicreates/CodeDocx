use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// Primary payload requested by the supervisor/extension to generate a .docx file.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DocumentRequest {
    pub title: String,
    #[serde(default)]
    pub subtitle: Option<String>,
    #[serde(default)]
    pub author: Option<String>,
    #[serde(default)]
    pub styling: StyleConfig,
    #[serde(default)]
    pub metadata: Option<MetadataBlock>,
    #[serde(default)]
    pub blocks: Vec<DocBlock>,
}

/// Document-wide styling configuration.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StyleConfig {
    #[serde(default = "default_font_family")]
    pub font_family: String,
    #[serde(default = "default_code_font")]
    pub code_font_family: String,
    #[serde(default = "default_primary_color")]
    pub primary_color: String,
    #[serde(default = "default_secondary_color")]
    pub secondary_color: String,
    #[serde(default = "default_code_theme")]
    pub code_theme: String,
    #[serde(default)]
    pub page_margins: PageMargins,
}

fn default_font_family() -> String {
    "Calibri".to_string()
}
fn default_code_font() -> String {
    "Consolas".to_string()
}
fn default_primary_color() -> String {
    "003366".to_string()
}
fn default_secondary_color() -> String {
    "4A5568".to_string()
}
fn default_code_theme() -> String {
    "base16-ocean.dark".to_string()
}

impl Default for StyleConfig {
    fn default() -> Self {
        Self {
            font_family: default_font_family(),
            code_font_family: default_code_font(),
            primary_color: default_primary_color(),
            secondary_color: default_secondary_color(),
            code_theme: default_code_theme(),
            page_margins: PageMargins::default(),
        }
    }
}

/// Page margins in twips (1440 twips = 1 inch).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PageMargins {
    pub top: u32,
    pub bottom: u32,
    pub left: u32,
    pub right: u32,
}

impl Default for PageMargins {
    fn default() -> Self {
        Self {
            top: 1440,
            bottom: 1440,
            left: 1440,
            right: 1440,
        }
    }
}

/// Academic / Student metadata key-value pairs.
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct MetadataBlock {
    #[serde(flatten)]
    pub fields: HashMap<String, String>,
}

/// Content blocks compiled into the document.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum DocBlock {
    Header {
        title: String,
        #[serde(default)]
        subtitle: Option<String>,
    },
    MetadataTable {
        #[serde(default)]
        fields: HashMap<String, String>,
    },
    Section {
        title: String,
        #[serde(default)]
        content: Option<String>,
    },
    CodeSnapshot(CodeBlock),
    ExecutionOutput(OutputBlock),
    PlotGallery {
        images: Vec<ImageBlock>,
    },
    Image(ImageBlock),
    Table(TableBlock),
    Markdown {
        content: String,
    },
}

/// Block representing syntax-highlighted code.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CodeBlock {
    pub code: String,
    pub language: String,
    #[serde(default)]
    pub filename: Option<String>,
    #[serde(default = "default_true")]
    pub line_numbers: bool,
    #[serde(default = "default_true")]
    pub window_chrome: bool,
    #[serde(default)]
    pub theme: Option<String>,
}

fn default_true() -> bool {
    true
}

/// Block representing command-line / terminal output.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OutputBlock {
    #[serde(default)]
    pub stdout: String,
    #[serde(default)]
    pub stderr: String,
    #[serde(default)]
    pub execution_time_ms: Option<u64>,
    #[serde(default)]
    pub exit_code: i32,
    #[serde(default)]
    pub theme: Option<String>,
}

/// Block representing an embedded image (Matplotlib, CDP preview, ADB screen).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ImageBlock {
    #[serde(default)]
    pub title: Option<String>,
    pub base64_png: String,
    #[serde(default)]
    pub caption: Option<String>,
    #[serde(default)]
    pub width_pt: Option<u32>,
}

/// Block representing tabular data (e.g., Pandas DataFrame).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TableBlock {
    #[serde(default)]
    pub title: Option<String>,
    pub headers: Vec<String>,
    pub rows: Vec<Vec<String>>,
}
