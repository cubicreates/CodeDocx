import * as vscode from 'vscode';
import * as path from 'path';
import * as fs from 'fs';
import { CliBridge, CliBridgeOptions } from '../bridge/cliBridge';

export async function compileActiveFileCommand(): Promise<void> {
  const editor = vscode.window.activeTextEditor;
  if (!editor) {
    vscode.window.showErrorMessage('CodeDocx: No active file to compile.');
    return;
  }

  const document = editor.document;
  const filePath = document.uri.fsPath;

  if (document.isUntitled) {
    vscode.window.showErrorMessage('CodeDocx: Please save the file before compiling.');
    return;
  }

  // 1. Output Requirements QuickPick
  const options = [
    {
      label: '$(play) Run & Capture',
      description: 'Executes code in background sandbox, captures console outputs and plots.',
      mode: 'run',
    },
    {
      label: '$(input) Custom Inputs',
      description: 'Prompts for interactive stdin inputs before executing.',
      mode: 'custom_inputs',
    },
    {
      label: '$(code) Code Only',
      description: 'Generates high-res syntax snapshot card without running the program.',
      mode: 'code_only',
    },
  ];

  const selection = await vscode.window.showQuickPick(options, {
    placeHolder: 'Select Compilation Mode for CodeDocx Report',
  });

  if (!selection) {
    return;
  }

  let stdinData = '';
  if (selection.mode === 'custom_inputs') {
    const input = await vscode.window.showInputBox({
      prompt: 'Enter standard input (stdin) for the program:',
      placeHolder: 'e.g. 5\n10 20 30 40 50',
    });
    if (input === undefined) {
      return; // Cancelled
    }
    stdinData = input;
  }

  // 2. Read .codedocx.json config if available
  let metadata: Record<string, string> = {};
  let theme: string | undefined;

  const workspaceFolders = vscode.workspace.workspaceFolders;
  if (workspaceFolders) {
    const configPath = path.join(workspaceFolders[0].uri.fsPath, '.codedocx.json');
    if (fs.existsSync(configPath)) {
      try {
        const rawConfig = fs.readFileSync(configPath, 'utf8');
        const parsed = JSON.parse(rawConfig);
        if (parsed.metadata) {
          metadata = parsed.metadata;
        }
        if (parsed.styling?.codeTheme) {
          theme = parsed.styling.codeTheme;
        }
      } catch (e) {
        console.warn('Failed to parse .codedocx.json', e);
      }
    }
  }

  const userConfig = vscode.workspace.getConfiguration('codedocx');
  if (!theme) {
    theme = userConfig.get<string>('defaultTheme', 'base16-ocean.dark');
  }
  const capturePlots = userConfig.get<boolean>('capturePlots', true);
  const autoOpen = userConfig.get<boolean>('autoOpenDocx', true);

  const bridgeOptions: CliBridgeOptions = {
    sourcePath: filePath,
    codeOnly: selection.mode === 'code_only',
    stdinData: stdinData,
    capturePlots: capturePlots,
    theme: theme,
    metadata: metadata,
  };

  // 3. Progress Window
  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'CodeDocx',
      cancellable: false,
    },
    async (progress) => {
      try {
        progress.report({ message: `Compiling ${path.basename(filePath)}...` });
        const generatedDocx = await CliBridge.compile(bridgeOptions, progress);

        vscode.window
          .showInformationMessage(
            `CodeDocx report created: ${path.basename(generatedDocx)}`,
            'Open Report',
            'Reveal in File Explorer'
          )
          .then((action) => {
            if (action === 'Open Report') {
              vscode.env.openExternal(vscode.Uri.file(generatedDocx));
            } else if (action === 'Reveal in File Explorer') {
              vscode.commands.executeCommand('revealFileInOS', vscode.Uri.file(generatedDocx));
            }
          });

        if (autoOpen) {
          vscode.commands.executeCommand('revealFileInOS', vscode.Uri.file(generatedDocx));
        }
      } catch (err: any) {
        vscode.window.showErrorMessage(`CodeDocx Compilation Error: ${err.message || err}`);
      }
    }
  );
}
