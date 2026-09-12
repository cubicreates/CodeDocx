use resvg::tiny_skia;
use resvg::usvg;
use syntect::easy::HighlightLines;
use syntect::highlighting::{Color, FontStyle, Style, Theme, ThemeSet};
use syntect::parsing::SyntaxSet;
use thiserror::Error;

#[derive(Error, Debug)]
pub enum SyntaxError {
    #[error("Theme error: {0}")]
    ThemeNotFound(String),
    #[error("SVG parsing error: {0}")]
    SvgParse(#[from] usvg::Error),
    #[error("Image rendering error: {0}")]
    RenderError(String),
}

/// Tokenizes source code, renders an SVG with window chrome and line numbers,
/// and rasterizes it into a high-DPI 300 DPI PNG buffer.
pub fn render_code_card_png(
    code: &str,
    language: &str,
    filename: Option<&str>,
    theme_name: Option<&str>,
    window_chrome: bool,
    show_line_numbers: bool,
) -> Result<Vec<u8>, SyntaxError> {
    let ps = SyntaxSet::load_defaults_newlines();
    let ts = ThemeSet::load_defaults();

    // Select theme or fallback
    let theme_key = theme_name.unwrap_or("base16-ocean.dark");
    let theme: &Theme = ts
        .themes
        .get(theme_key)
        .or_else(|| ts.themes.get("base16-ocean.dark"))
        .or_else(|| ts.themes.values().next())
        .ok_or_else(|| SyntaxError::ThemeNotFound("No syntax themes available".to_string()))?;

    // Determine syntax definition
    let syntax = ps
        .find_syntax_by_token(language)
        .or_else(|| ps.find_syntax_by_extension(language))
        .unwrap_or_else(|| ps.find_syntax_plain_text());

    let mut highlighter = HighlightLines::new(syntax, theme);
    let lines: Vec<&str> = code.lines().collect();
    let line_count = lines.len().max(1);

    // Calculate dimensions
    let font_size = 14.0f32;
    let line_height = 22.0f32;
    let char_width = 8.4f32;
    let gutter_width = if show_line_numbers {
        let digits = line_count.to_string().len() as f32;
        (digits * char_width + 30.0).max(45.0)
    } else {
        16.0
    };

    let title_bar_height = if window_chrome { 42.0f32 } else { 16.0f32 };
    let bottom_padding = 20.0f32;

    // Find max line length for width calculation
    let max_line_len = lines.iter().map(|l| l.chars().count()).max().unwrap_or(40);
    let content_width = (max_line_len as f32 * char_width) + 40.0;
    let card_width = (gutter_width + content_width).max(640.0).min(1800.0);
    let card_height = title_bar_height + (line_count as f32 * line_height) + bottom_padding;

    // Theme background color
    let bg_color = theme.settings.background.unwrap_or(Color {
        r: 30,
        g: 34,
        b: 42,
        a: 255,
    });
    let bg_hex = format!("#{:02x}{:02x}{:02x}", bg_color.r, bg_color.g, bg_color.b);
    let gutter_color = "#5c6370";

    // Generate SVG string
    let mut svg = String::with_capacity(16384);
    svg.push_str(&format!(
        r##"<svg xmlns="http://www.w3.org/2000/svg" width="{:.1}" height="{:.1}" viewBox="0 0 {:.1} {:.1}">
  <defs>
    <filter id="shadow" x="-5%" y="-5%" width="110%" height="110%">
      <feDropShadow dx="0" dy="8" stdDeviation="12" flood-color="#000000" flood-opacity="0.35"/>
    </filter>
  </defs>
  <rect x="0" y="0" width="{:.1}" height="{:.1}" rx="10" ry="10" fill="{}" />
"##,
        card_width, card_height, card_width, card_height, card_width, card_height, bg_hex
    ));

    if window_chrome {
        // Window title bar separator line
        svg.push_str(&format!(
            r##"  <line x1="0" y1="{:.1}" x2="{:.1}" y2="{:.1}" stroke="#ffffff" stroke-opacity="0.08" stroke-width="1"/>
"##,
            title_bar_height, card_width, title_bar_height
        ));

        // macOS Window Control Buttons (Red, Yellow, Green)
        svg.push_str(
            r##"  <circle cx="20" cy="21" r="6" fill="#FF5F56"/>
  <circle cx="40" cy="21" r="6" fill="#FFBD2E"/>
  <circle cx="60" cy="21" r="6" fill="#27C93F"/>
"##,
        );

        // Centered or left filename
        if let Some(fname) = filename {
            let escaped_fname = escape_xml(fname);
            svg.push_str(&format!(
                r##"  <text x="{:.1}" y="25" fill="#abb2bf" font-family="'JetBrains Mono', Consolas, 'Courier New', monospace" font-size="12" font-weight="500" text-anchor="middle">{}</text>
"##,
                card_width / 2.0,
                escaped_fname
            ));
        }
    }

    // Render code and line numbers
    let mut current_y = title_bar_height + 22.0;

    let fallback_style = Style {
        foreground: theme.settings.foreground.unwrap_or(Color::WHITE),
        background: theme.settings.background.unwrap_or(Color::BLACK),
        font_style: FontStyle::empty(),
    };

    for (idx, line) in lines.iter().enumerate() {
        let line_num = idx + 1;

        if show_line_numbers {
            svg.push_str(&format!(
                r##"  <text x="{:.1}" y="{:.1}" fill="{}" font-family="Consolas, 'Courier New', monospace" font-size="{:.1}" text-anchor="end">{}</text>
"##,
                gutter_width - 14.0,
                current_y,
                gutter_color,
                font_size,
                line_num
            ));
        }

        // Highlight syntax spans
        let ranges = highlighter
            .highlight_line(line, &ps)
            .unwrap_or_else(|_| vec![(fallback_style, line)]);

        let mut current_x = gutter_width + 8.0;

        for (style, text) in ranges {
            let color_hex = format!(
                "#{:02x}{:02x}{:02x}",
                style.foreground.r, style.foreground.g, style.foreground.b
            );
            let escaped_text = escape_xml(text);
            let span_len = text.chars().count() as f32 * char_width;

            svg.push_str(&format!(
                r##"  <text x="{:.1}" y="{:.1}" fill="{}" font-family="Consolas, 'Courier New', monospace" font-size="{:.1}" xml:space="preserve">{}</text>
"##,
                current_x, current_y, color_hex, font_size, escaped_text
            ));

            current_x += span_len;
        }

        current_y += line_height;
    }

    svg.push_str("</svg>");

    let mut opt = usvg::Options::default();
    opt.font_family = "Consolas".to_string();
    let tree = usvg::Tree::from_str(&svg, &opt)?;

    // 300 DPI scaling factor: 300.0 / 96.0 = 3.125
    let scale = 300.0f32 / 96.0f32;
    let pix_width = ((card_width * scale) as u32).max(1);
    let pix_height = ((card_height * scale) as u32).max(1);

    let mut pixmap = tiny_skia::Pixmap::new(pix_width, pix_height)
        .ok_or_else(|| SyntaxError::RenderError("Failed to allocate pixmap buffer".to_string()))?;

    let transform = tiny_skia::Transform::from_scale(scale, scale);
    resvg::render(&tree, transform, &mut pixmap.as_mut());

    pixmap
        .encode_png()
        .map_err(|e| SyntaxError::RenderError(format!("PNG encoding failed: {}", e)))
}

/// Helper function to escape XML entities for SVG text nodes.
fn escape_xml(input: &str) -> String {
    let mut escaped = String::with_capacity(input.len());
    for c in input.chars() {
        match c {
            '&' => escaped.push_str("&amp;"),
            '<' => escaped.push_str("&lt;"),
            '>' => escaped.push_str("&gt;"),
            '"' => escaped.push_str("&quot;"),
            '\'' => escaped.push_str("&apos;"),
            _ => escaped.push(c),
        }
    }
    escaped
}
