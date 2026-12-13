import { defineTranslations, type PluginClientContext, useRpc, useTranslation } from "@getpaseo/plugin/client";
import { SidebarRow } from "@getpaseo/plugin/client/ui";
import { useState } from "react";
import { launchRpc } from "./shared/launch";

// 依 Paseo 的介面語言顯示；沒有對應語言時用英文。zh-TW、zh-HK 等會退到 zh（繁中）。
const zhHans = {
  launch: "启动桌宠",
  status: { started: "桌宠已启动", running: "桌宠已经开着", missing: "找不到 pets.exe", failed: "启动失败" },
};
const zhHant = {
  launch: "啟動桌寵",
  status: { started: "桌寵已啟動", running: "桌寵已經開著", missing: "找不到 pets.exe", failed: "啟動失敗" },
};
const messages = defineTranslations({
  resources: {
    en: {
      launch: "Launch pet",
      status: { started: "Pet started", running: "Pet is already running", missing: "pets.exe not found", failed: "Launch failed" },
    },
    zh: zhHant,
    "zh-CN": zhHans,
    "zh-Hans": zhHans,
  },
});

type Status = "started" | "running" | "missing" | "failed";

function LaunchRow() {
  const launch = useRpc(launchRpc);
  const { t } = useTranslation(messages);
  const [status, setStatus] = useState<Status>();
  const [busy, setBusy] = useState(false);

  const onPress = async () => {
    if (busy) return;
    setBusy(true);
    let result: Status = "failed";
    try {
      result = (await launch({})).status;
    } catch {
      // 失敗時顯示「啟動失敗」，細節在插件 log。
    }
    setBusy(false);
    setStatus(result);
    setTimeout(() => setStatus(undefined), 3_000);
  };

  return <SidebarRow icon="Cat" label={status ? t(`status.${status}`) : t("launch")} onPress={onPress} />;
}

export default function contribute(client: PluginClientContext) {
  const title = messages.message("launch");
  const offs = [
    client.addSidebarFooterItem({ id: "launch", title, Component: LaunchRow }),
    client.addCommandCenterItem({
      id: "launch",
      title,
      icon: "Cat",
      keywords: ["pet", "pets", "launch", "桌寵", "桌宠"],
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
