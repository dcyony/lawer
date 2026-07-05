"use client";

import { AppHeader } from "@/components/layout/app-header";
import { Card, CardContent } from "@/components/ui/card";

export default function DocumentsPage() {
  return (
    <>
      <AppHeader title="文档管理" />
      <div className="flex-1 p-6">
        <Card>
          <CardContent className="space-y-3 p-6 text-sm text-muted-foreground">
            <p>文档需关联具体案件上传与管理。</p>
            <p>请进入「案件管理」选择案件，在案件详情中上传文档。</p>
            <p className="text-xs">单文件最大 50MB；支持 pdf、doc、docx、xls、xlsx、jpg、jpeg、png、txt。</p>
          </CardContent>
        </Card>
      </div>
    </>
  );
}
