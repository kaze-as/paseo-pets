import { type PluginClientContext, useRpc } from "@getpaseo/plugin/client";
import { SidebarRow } from "@getpaseo/plugin/client/ui";
import { useState } from "react";
import { launchRpc } from "./shared/launch";

const LABELS = {
  started: "桌寵已啟動",
  running: "桌寵已經開著",
  missing: "找不到 pets.exe",
  failed: "啟動失敗",
} as const;

function LaunchRow() {
  const launch = useRpc(launchRpc);
  const [label, setLabel] = useState<string>();
  const [busy, setBusy] = useState(false);

  const onPress = async () => {
    if (busy) return;
    setBusy(true);
    let result: keyof typeof LABELS = "failed";
    try {
      result = (await launch({})).status;
    } catch {
      // 失敗時顯示「啟動失敗」，細節在插件 log。
    }
    setBusy(false);
    setLabel(LABELS[result]);
    setTimeout(() => setLabel(undefined), 3_000);
  };

  return <SidebarRow icon="Cat" label={label ?? "啟動桌寵"} onPress={onPress} />;
}

export default function contribute(client: PluginClientContext) {
  const offs = [
    client.addSidebarFooterItem({ id: "launch", title: "啟動桌寵", Component: LaunchRow }),
    client.addCommandCenterItem({
      id: "launch",
      title: "啟動桌寵",
      icon: "Cat",
      keywords: ["pet", "pets", "桌寵"],
      context: "global",
      async onSelect({ rpc }) {
        await rpc(launchRpc, {});
      },
    }),
  ];
  return () => {
    for (const off of offs) off();
  };
}
