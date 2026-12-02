"use client";

import * as React from "react";

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { api } from "@/lib/api";

/** 版本信息卡片：本构建为本地部署版，不接外部更新源。 */
export function UpdateCard() {
  const [version, setVersion] = React.useState("");
  React.useEffect(() => {
    api
      .health()
      .then((h) => setVersion((h.version ?? "").replace(/^v(?=\d)/, "")))
      .catch(() => setVersion(""));
  }, []);
  return (
    <Card>
      <CardHeader>
        <CardTitle>版本</CardTitle>
        <CardDescription>本地部署版 · 不接外部更新源</CardDescription>
      </CardHeader>
      <CardContent className="text-sm text-muted-foreground">
        当前版本：{version || "未知"}
      </CardContent>
    </Card>
  );
}
