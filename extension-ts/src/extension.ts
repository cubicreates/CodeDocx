import * as vscode from 'vscode';
import { compileActiveFileCommand } from './commands/compile';
import { selectTemplateCommand } from './commands/templatePicker';
import { TemplateStudioPanel } from './webview/templateStudio';

let statusBarItem: vscode.StatusBarItem;

export function activate(context: vscode.ExtensionContext) {
  console.log('CodeDocx extension is now active.');

  // 1. Register Compile Command
  const compileCmd = vscode.commands.registerCommand(
    'codedocx.compileActiveFile',
    async () => {
      await compileActiveFileCommand();
    }
  );

  // 2. Register Template Studio Command
  const studioCmd = vscode.commands.registerCommand(
    'codedocx.openTemplateStudio',
    () => {
      TemplateStudioPanel.createOrShow(context.extensionUri);
    }
  );

  // 3. Register Template Picker Command
  const pickerCmd = vscode.commands.registerCommand(
    'codedocx.selectTemplate',
    async () => {
      await selectTemplateCommand();
    }
  );

  // 4. Status Bar Item
  statusBarItem = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Right, 100);
  statusBarItem.command = 'codedocx.compileActiveFile';
  statusBarItem.text = '$(file-pdf) CodeDocx';
  statusBarItem.tooltip = 'Compile active file to styled .docx lab report (Ctrl+Alt+D)';

  const updateStatusBar = (editor: vscode.TextEditor | undefined) => {
    if (!editor) {
      statusBarItem.hide();
      return;
    }

    const ext = editor.document.uri.fsPath.split('.').pop()?.toLowerCase();
    const supported = ['cpp', 'c', 'cc', 'cxx', 'py', 'java', 'go', 'rs', 'js', 'ts', 'ipynb'];

    if (ext && supported.includes(ext)) {
      statusBarItem.show();
    } else {
      statusBarItem.hide();
    }
  };

  vscode.window.onDidChangeActiveTextEditor(updateStatusBar, null, context.subscriptions);
  updateStatusBar(vscode.window.activeTextEditor);

  context.subscriptions.push(compileCmd, studioCmd, pickerCmd, statusBarItem);
}

export function deactivate() {
  if (statusBarItem) {
    statusBarItem.dispose();
  }
}
