import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export function SidebarSupportCard() {
  return (
    <Card size="sm" className="overflow-hidden shadow-none group-data-[collapsible=icon]:hidden">
      <CardHeader className="min-w-0 px-4">
        <CardTitle className="truncate text-sm">ARTEX</CardTitle>
        <CardDescription className="line-clamp-2">AI 自主渗透测试系统 · 本地部署版</CardDescription>
      </CardHeader>
    </Card>
  );
}
