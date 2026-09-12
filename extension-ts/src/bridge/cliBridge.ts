import * as vscode from 'vscode';
import * as cp from 'child_process';
import * as path from 'path';
import * as fs from 'fs';

export interface CliBridgeOptions {
  sourcePath: string;
  outputPath?: string;
  stdinData?: string;
  codeOnly?: boolean;
  capturePlots?: boolean;
  theme?: string;
  metadata?: Record<string, string>;
  templateConfig?: any;
}

export interface CliResponse {
  success: boolean;
  outputPath?: string;
  error?: string;
}

export class CliBridge {
  /**
   * Discovers the path to the codedocx-cli executable.
   */
  public static async resolveCliPath(): Promise<string> {
    const config = vscode.workspace.getConfiguration('codedocx');
    const customPath = config.get<string>('cliPath');

    if (customPath && customPath.trim() !== '') {
      if (fs.existsSync(customPath)) {
        return customPath;
      }
      vscode.window.showWarningMessage(`Custom codedocx-cli path not found: ${customPath}. Falling back to search.`);
    }

    const binaryName = process.platform === 'win32' ? 'codedocx-cli.exe' : 'codedocx-cli';

    // 1. Search in workspace bin/ folder
    const workspaceFolders = vscode.workspace.workspaceFolders;
    if (workspaceFolders) {
      for (const folder of workspaceFolders) {
        const localBin = path.join(folder.uri.fsPath, 'bin', binaryName);
        if (fs.existsSync(localBin)) {
          return localBin;
        }
        // Also check supervisor-go folder
        const supervisorBin = path.join(folder.uri.fsPath, 'supervisor-go', binaryName);
        if (fs.existsSync(supervisorBin)) {
          return supervisorBin;
        }
      }
    }

    // 2. Search PATH environment variable
    const pathDirs = (process.env.PATH || '').split(path.delimiter);
    for (const dir of pathDirs) {
      const fullPath = path.join(dir, binaryName);
      if (fs.existsSync(fullPath)) {
        return fullPath;
      }
    }

    // Default to binaryName in current PATH
    return binaryName;
  }

  /**
   * Executes code compilation via codedocx-cli.
   */
  public static async compile(options: CliBridgeOptions, progress?: vscode.Progress<{ message?: string }>): Promise<string> {
    const cliPath = await this.resolveCliPath();

    if (progress) {
      progress.report({ message: 'Invoking CodeDocx Supervisor...' });
    }

    const args: string[] = ['run', options.sourcePath];

    if (options.outputPath) {
      args.push('--output', options.outputPath);
    }

    if (options.codeOnly) {
      args.push('--code-only');
    }

    if (options.capturePlots) {
      args.push('--capture-plots');
    }

    if (options.theme) {
      args.push('--theme', options.theme);
    }

    if (options.stdinData) {
      args.push('--stdin', options.stdinData);
    }

    if (options.metadata && Object.keys(options.metadata).length > 0) {
      const metaPairs = Object.entries(options.metadata)
        .map(([k, v]) => `${k}=${v}`)
        .join(',');
      args.push('--metadata', metaPairs);
    }

    return new Promise<string>((resolve, reject) => {
      const proc = cp.spawn(cliPath, args, {
        cwd: path.dirname(options.sourcePath),
        env: { ...process.env },
      });

      let stdout = '';
      let stderr = '';

      proc.stdout.on('data', (data) => {
        stdout += data.toString();
      });

      proc.stderr.on('data', (data) => {
        stderr += data.toString();
      });

      proc.on('close', (code) => {
        if (code === 0) {
          // Expected output path or derive from source path
          const ext = path.extname(options.sourcePath);
          const defaultOutput = options.outputPath || options.sourcePath.replace(new RegExp(`\\${ext}$`), '_Report.docx');
          resolve(defaultOutput);
        } else {
          const errMsg = stderr || stdout || `Process exited with code ${code}`;
          reject(new Error(errMsg));
        }
      });

      proc.on('error', (err) => {
        reject(new Error(`Failed to spawn codedocx-cli: ${err.message}. Ensure codedocx-cli is installed and built.`));
      });
    });
  }
}
