import { spawn } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { homedir } from "node:os";
import { dirname, join, resolve } from "node:path";

/**
 * 找 pets.exe：先看環境變數 PETS_EXE，再到插件資料夾旁的 ../pet/pets.exe 找。
 * 插件程序的工作目錄不是插件資料夾，所以從 Paseo 設定檔裡的安裝路徑推回去。
 */
export function petExe(): string {
  if (process.env.PETS_EXE) return process.env.PETS_EXE;
  const home = process.env.PASEO_HOME || join(homedir(), ".paseo");
  const fallback = join(home, "..", "pet", "pets.exe");
  try {
    const config = JSON.parse(readFileSync(join(home, "config.json"), "utf8"));
    const plugins = Object.values(config.plugins ?? {}) as { path?: string }[];
    for (const p of plugins) {
      if (!p.path) continue;
      const exe = resolve(p.path, "..", "pet", "pets.exe");
      if (existsSync(exe)) return exe;
    }
  } catch {
    // 設定檔讀不到就回報找不到
  }
  return fallback;
}

/** 啟動桌寵，與插件程序脫鉤，插件重載或停止時桌寵不會跟著關。 */
export function startPet(exe: string): boolean {
  if (!existsSync(exe)) return false;
  spawn(exe, [], { cwd: dirname(exe), detached: true, stdio: "ignore" }).unref();
  return true;
}
