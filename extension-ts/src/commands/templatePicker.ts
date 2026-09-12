import * as vscode from 'vscode';
import * as path from 'path';
import * as fs from 'fs';

const DEFAULT_ACADEMIC_TEMPLATE = {
  $schema: 'https://codedocx.dev/schemas/template.schema.json',
  templateName: 'University Lab Submission',
  author: 'Student Name',
  styling: {
    fontFamily: 'Calibri',
    codeFontFamily: 'Consolas',
    primaryColor: '003366',
    secondaryColor: '4A5568',
    codeTheme: 'base16-ocean.dark',
    pageMargins: {
      top: 1440,
      bottom: 1440,
      left: 1440,
      right: 1440,
    },
  },
  metadata: {
    institution: 'Department of Computer Science & Engineering',
    studentName: 'Student Name',
    rollNumber: '2026-CS-0001',
    subject: 'Data Structures & Algorithms',
    semester: 'IV',
  },
  blocks: [
    { type: 'header' },
    { type: 'metadata_table' },
    { type: 'section', title: 'Aim & Objective' },
    { type: 'code_snapshot', windowChrome: true, lineNumbers: true },
    { type: 'execution_output', theme: 'terminal_dark' },
    { type: 'plot_gallery' },
  ],
};

export async function selectTemplateCommand(): Promise<void> {
  const workspaceFolders = vscode.workspace.workspaceFolders;
  if (!workspaceFolders) {
    vscode.window.showErrorMessage('CodeDocx: Open a workspace folder to manage templates.');
    return;
  }

  const rootPath = workspaceFolders[0].uri.fsPath;
  const configPath = path.join(rootPath, '.codedocx.json');

  const options = [
    {
      label: '$(file-code) Initialize Default Academic Template',
      description: 'Creates a standard .codedocx.json configuration in workspace root.',
      action: 'init',
    },
    {
      label: '$(edit) Open Template Studio',
      description: 'Visually edit template headers, metadata, and styling.',
      action: 'studio',
    },
    {
      label: '$(json) Open .codedocx.json Directly',
      description: 'Edit raw template configuration JSON in editor.',
      action: 'open_json',
    },
  ];

  const picked = await vscode.window.showQuickPick(options, {
    placeHolder: 'CodeDocx Template Management',
  });

  if (!picked) {
    return;
  }

  if (picked.action === 'init') {
    if (fs.existsSync(configPath)) {
      const overwrite = await vscode.window.showWarningMessage(
        '.codedocx.json already exists in workspace. Overwrite?',
        'Overwrite',
        'Cancel'
      );
      if (overwrite !== 'Overwrite') {
        return;
      }
    }
    fs.writeFileSync(configPath, JSON.stringify(DEFAULT_ACADEMIC_TEMPLATE, null, 2), 'utf8');
    vscode.window.showInformationMessage('Initialized .codedocx.json template in workspace.');
    const doc = await vscode.workspace.openTextDocument(vscode.Uri.file(configPath));
    await vscode.window.showTextDocument(doc);
  } else if (picked.action === 'studio') {
    vscode.commands.executeCommand('codedocx.openTemplateStudio');
  } else if (picked.action === 'open_json') {
    if (!fs.existsSync(configPath)) {
      fs.writeFileSync(configPath, JSON.stringify(DEFAULT_ACADEMIC_TEMPLATE, null, 2), 'utf8');
    }
    const doc = await vscode.workspace.openTextDocument(vscode.Uri.file(configPath));
    await vscode.window.showTextDocument(doc);
  }
}
