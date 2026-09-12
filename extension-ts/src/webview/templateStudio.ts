import * as vscode from 'vscode';
import * as path from 'path';
import * as fs from 'fs';

export class TemplateStudioPanel {
  public static currentPanel: TemplateStudioPanel | undefined;
  private readonly _panel: vscode.WebviewPanel;
  private readonly _extensionUri: vscode.Uri;
  private _disposables: vscode.Disposable[] = [];

  public static createOrShow(extensionUri: vscode.Uri) {
    const column = vscode.window.activeTextEditor
      ? vscode.window.activeTextEditor.viewColumn
      : undefined;

    if (TemplateStudioPanel.currentPanel) {
      TemplateStudioPanel.currentPanel._panel.reveal(column);
      return;
    }

    const panel = vscode.window.createWebviewPanel(
      'codedocxTemplateStudio',
      'CodeDocx Template Studio',
      column || vscode.ViewColumn.One,
      {
        enableScripts: true,
        localResourceRoots: [vscode.Uri.joinPath(extensionUri, 'media')],
      }
    );

    TemplateStudioPanel.currentPanel = new TemplateStudioPanel(panel, extensionUri);
  }

  private constructor(panel: vscode.WebviewPanel, extensionUri: vscode.Uri) {
    this._panel = panel;
    this._extensionUri = extensionUri;

    this._update();

    this._panel.onDidDispose(() => this.dispose(), null, this._disposables);

    this._panel.webview.onDidReceiveMessage(
      async (message) => {
        switch (message.command) {
          case 'saveTemplate':
            await this._saveTemplate(message.data);
            return;
        }
      },
      null,
      this._disposables
    );
  }

  private async _saveTemplate(templateData: any) {
    const workspaceFolders = vscode.workspace.workspaceFolders;
    if (!workspaceFolders) {
      vscode.window.showErrorMessage('CodeDocx: Open a workspace folder to save the template.');
      return;
    }

    const configPath = path.join(workspaceFolders[0].uri.fsPath, '.codedocx.json');
    try {
      fs.writeFileSync(configPath, JSON.stringify(templateData, null, 2), 'utf8');
      vscode.window.showInformationMessage('Successfully saved .codedocx.json configuration.');
    } catch (err: any) {
      vscode.window.showErrorMessage(`Failed to save template: ${err.message}`);
    }
  }

  private _getCurrentTemplate(): any {
    const workspaceFolders = vscode.workspace.workspaceFolders;
    if (workspaceFolders) {
      const configPath = path.join(workspaceFolders[0].uri.fsPath, '.codedocx.json');
      if (fs.existsSync(configPath)) {
        try {
          return JSON.parse(fs.readFileSync(configPath, 'utf8'));
        } catch {
          // ignore
        }
      }
    }
    return {
      templateName: 'University Lab Submission',
      author: 'Student Name',
      styling: {
        fontFamily: 'Calibri',
        primaryColor: '003366',
        secondaryColor: '4A5568',
        codeTheme: 'base16-ocean.dark',
      },
      metadata: {
        institution: 'Department of Computer Science & Engineering',
        studentName: 'Student Name',
        rollNumber: '2026-CS-0001',
        subject: 'Design & Analysis of Algorithms',
        semester: 'IV',
      },
    };
  }

  private _update() {
    const webview = this._panel.webview;
    this._panel.title = 'CodeDocx Template Studio';
    this._panel.webview.html = this._getHtmlForWebview(webview);
  }

  private _getHtmlForWebview(webview: vscode.Webview): string {
    const cssUri = webview.asWebviewUri(vscode.Uri.joinPath(this._extensionUri, 'media', 'templateStudio.css'));
    const currentData = this._getCurrentTemplate();
    const dataJson = JSON.stringify(currentData);

    return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>CodeDocx Template Studio</title>
  <link rel="stylesheet" href="${cssUri}">
</head>
<body>
  <div class="container">
    <header>
      <h1>CodeDocx Template Studio</h1>
      <p class="subtitle">Customize report layout, academic metadata, and typography tokens.</p>
    </header>

    <div class="card">
      <h2>Template Details</h2>
      <div class="form-grid">
        <div class="form-group">
          <label for="templateName">Template Name</label>
          <input type="text" id="templateName" value="${escapeHtml(currentData.templateName || '')}">
        </div>
        <div class="form-group">
          <label for="author">Author</label>
          <input type="text" id="author" value="${escapeHtml(currentData.author || '')}">
        </div>
      </div>
    </div>

    <div class="card">
      <h2>Academic & Student Metadata</h2>
      <div class="form-grid">
        <div class="form-group">
          <label for="studentName">Student Name</label>
          <input type="text" id="studentName" value="${escapeHtml(currentData.metadata?.studentName || '')}">
        </div>
        <div class="form-group">
          <label for="rollNumber">Roll / Registration Number</label>
          <input type="text" id="rollNumber" value="${escapeHtml(currentData.metadata?.rollNumber || '')}">
        </div>
        <div class="form-group">
          <label for="institution">Institution / Department</label>
          <input type="text" id="institution" value="${escapeHtml(currentData.metadata?.institution || '')}">
        </div>
        <div class="form-group">
          <label for="subject">Subject / Course</label>
          <input type="text" id="subject" value="${escapeHtml(currentData.metadata?.subject || '')}">
        </div>
        <div class="form-group">
          <label for="semester">Semester / Term</label>
          <input type="text" id="semester" value="${escapeHtml(currentData.metadata?.semester || '')}">
        </div>
      </div>
    </div>

    <div class="card">
      <h2>Visual Styling & Palette</h2>
      <div class="form-grid">
        <div class="form-group">
          <label for="fontFamily">Body Typography</label>
          <select id="fontFamily">
            <option value="Calibri">Calibri</option>
            <option value="Times New Roman">Times New Roman</option>
            <option value="Arial">Arial</option>
            <option value="Segoe UI">Segoe UI</option>
          </select>
        </div>
        <div class="form-group">
          <label for="codeTheme">Code Syntax Theme</label>
          <select id="codeTheme">
            <option value="base16-ocean.dark">base16-ocean.dark (Default)</option>
            <option value="base16-eighties.dark">base16-eighties.dark</option>
            <option value="base16-mocha.dark">base16-mocha.dark</option>
            <option value="Solarized (dark)">Solarized (dark)</option>
            <option value="Solarized (light)">Solarized (light)</option>
            <option value="InspiredGitHub">InspiredGitHub</option>
          </select>
        </div>
        <div class="form-group">
          <label for="primaryColor">Primary Accent Color</label>
          <div class="color-input-wrap">
            <input type="color" id="primaryColorPicker" value="#${currentData.styling?.primaryColor || '003366'}">
            <input type="text" id="primaryColor" value="${currentData.styling?.primaryColor || '003366'}">
          </div>
        </div>
      </div>
    </div>

    <div class="button-bar">
      <button class="primary" id="saveBtn">Save Template to .codedocx.json</button>
    </div>
  </div>

  <script>
    const vscode = acquireVsCodeApi();
    const initialData = ${dataJson};

    // Populate selects
    if (initialData.styling?.fontFamily) {
      document.getElementById('fontFamily').value = initialData.styling.fontFamily;
    }
    if (initialData.styling?.codeTheme) {
      document.getElementById('codeTheme').value = initialData.styling.codeTheme;
    }

    // Link color picker with text input
    const picker = document.getElementById('primaryColorPicker');
    const colorText = document.getElementById('primaryColor');
    picker.addEventListener('input', (e) => {
      colorText.value = e.target.value.replace('#', '');
    });
    colorText.addEventListener('input', (e) => {
      if (/^[0-9A-Fa-f]{6}$/.test(e.target.value)) {
        picker.value = '#' + e.target.value;
      }
    });

    document.getElementById('saveBtn').addEventListener('click', () => {
      const template = {
        ...initialData,
        templateName: document.getElementById('templateName').value,
        author: document.getElementById('author').value,
        metadata: {
          ...initialData.metadata,
          studentName: document.getElementById('studentName').value,
          rollNumber: document.getElementById('rollNumber').value,
          institution: document.getElementById('institution').value,
          subject: document.getElementById('subject').value,
          semester: document.getElementById('semester').value,
        },
        styling: {
          ...initialData.styling,
          fontFamily: document.getElementById('fontFamily').value,
          codeTheme: document.getElementById('codeTheme').value,
          primaryColor: colorText.value.replace('#', ''),
        }
      };

      vscode.postMessage({
        command: 'saveTemplate',
        data: template
      });
    });
  </script>
</body>
</html>`;
  }

  public dispose() {
    TemplateStudioPanel.currentPanel = undefined;
    this._panel.dispose();
    while (this._disposables.length) {
      const x = this._disposables.pop();
      if (x) {
        x.dispose();
      }
    }
  }
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;');
}
