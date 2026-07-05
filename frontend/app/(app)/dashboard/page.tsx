"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  AlertTriangle,
  Briefcase,
  CalendarClock,
  CheckSquare,
  FileUp,
  FolderOpen,
  Scale,
} from "lucide-react";
import { AppHeader } from "@/components/layout/app-header";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { apiFetch } from "@/lib/api";
import { formatDate, formatDateTime } from "@/lib/utils";
import type { DashboardSummary, DashboardTask, DashboardTrial } from "@/types/api";

const STAT_CARDS = [
  { key: "case_count" as const, label: "案件总数", color: "text-blue-600", bg: "bg-blue-50", icon: Briefcase },
  { key: "active_case_count" as const, label: "进行中", color: "text-emerald-600", bg: "bg-emerald-50", icon: Scale },
  { key: "overdue_task_count" as const, label: "逾期任务", color: "text-red-600", bg: "bg-red-50", icon: AlertTriangle },
  { key: "today_task_count" as const, label: "今日任务", color: "text-amber-600", bg: "bg-amber-50", icon: CheckSquare },
];

function trialBarColor(index: number) {
  return ["bg-red-500", "bg-amber-500", "bg-blue-500"][index % 3];
}

export default function DashboardPage() {
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [tasks, setTasks] = useState<DashboardTask[]>([]);
  const [trials, setTrials] = useState<DashboardTrial[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([
      apiFetch<DashboardSummary>("/api/dashboard/summary"),
      apiFetch<DashboardTask[]>("/api/dashboard/my-tasks"),
      apiFetch<DashboardTrial[]>("/api/dashboard/upcoming-trials"),
    ])
      .then(([summaryData, taskData, trialData]) => {
        setSummary(summaryData);
        setTasks(taskData);
        setTrials(trialData);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"));
  }, []);

  const scheduleItems = trials.slice(0, 3);

  return (
    <>
      <AppHeader title="北京凯耀律师事务所 · 工作台" />
      <div className="flex-1 space-y-6 p-6">
        {error && <p className="text-sm text-destructive">{error}</p>}

        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          {STAT_CARDS.map(({ key, label, color, bg, icon: Icon }) => (
            <Card key={key}>
              <CardContent className="flex items-center justify-between p-6">
                <div>
                  <p className="text-sm text-muted-foreground">{label}</p>
                  <p className={`mt-2 text-3xl font-bold ${color}`}>{summary ? summary[key] : "-"}</p>
                </div>
                <div className={`rounded-xl p-3 ${bg}`}>
                  <Icon className={`h-6 w-6 ${color}`} />
                </div>
              </CardContent>
            </Card>
          ))}
        </div>

        <div className="grid gap-6 xl:grid-cols-2">
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="text-base">今日庭审与关键时限</CardTitle>
              <span className="text-sm text-muted-foreground">{formatDate(new Date().toISOString())}</span>
            </CardHeader>
            <CardContent className="space-y-4">
              {scheduleItems.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无近期庭审安排</p>
              ) : (
                scheduleItems.map((item, index) => (
                  <div key={item.id} className="flex gap-3">
                    <div className={`mt-1 h-12 w-1 rounded-full ${trialBarColor(index)}`} />
                    <div className="space-y-1">
                      <div className="flex items-center gap-2 text-xs text-muted-foreground">
                        <CalendarClock className="h-3.5 w-3.5" />
                        <span>{formatDateTime(item.trial_date)}</span>
                        <span className="font-semibold text-foreground">[开庭]</span>
                      </div>
                      <p className="font-medium">{item.title}</p>
                      <p className="text-sm text-muted-foreground">{item.case_no} · {item.status}</p>
                    </div>
                  </div>
                ))
              )}
            </CardContent>
          </Card>

          <div className="space-y-6">
            <Card className="border-none bg-brand-navy text-white">
              <CardHeader>
                <CardTitle className="text-base text-white">高频快捷发起</CardTitle>
              </CardHeader>
              <CardContent className="grid gap-3 sm:grid-cols-2">
                <Link href="/cases" className="rounded-xl bg-slate-800 p-4 transition hover:bg-slate-700">
                  <div className="mb-2 flex items-center gap-2 font-semibold">
                    <Briefcase className="h-4 w-4" />
                    新建案件
                  </div>
                  <p className="text-sm text-slate-400">录入案件基础信息</p>
                </Link>
                <Link href="/documents" className="rounded-xl bg-slate-800 p-4 transition hover:bg-slate-700">
                  <div className="mb-2 flex items-center gap-2 font-semibold">
                    <FileUp className="h-4 w-4" />
                    上传文档
                  </div>
                  <p className="text-sm text-slate-400">关联案件并归档</p>
                </Link>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">我的待办任务</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                {tasks.length === 0 ? (
                  <p className="text-sm text-muted-foreground">暂无待办任务</p>
                ) : (
                  tasks.slice(0, 5).map((task) => (
                    <div key={task.id} className="flex items-start justify-between gap-4">
                      <div>
                        <p className="font-medium">{task.title}</p>
                        <p className="text-xs text-muted-foreground">
                          案件 #{task.case_id} · {task.priority} · {task.status}
                        </p>
                      </div>
                      <span className="whitespace-nowrap text-xs text-muted-foreground">{formatDateTime(task.due_at)}</span>
                    </div>
                  ))
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">近期庭审概览</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                {trials.length === 0 ? (
                  <p className="text-sm text-muted-foreground">暂无数据</p>
                ) : (
                  trials.slice(0, 3).map((trial) => (
                    <div key={trial.id} className="flex items-center justify-between gap-4">
                      <div className="flex items-center gap-2">
                        <FolderOpen className="h-4 w-4 text-brand-primary" />
                        <div>
                          <p className="text-xs text-brand-primary">{trial.case_no}</p>
                          <p className="text-sm font-medium">{trial.title}</p>
                        </div>
                      </div>
                      <span className="text-xs text-muted-foreground">{formatDate(trial.trial_date)}</span>
                    </div>
                  ))
                )}
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </>
  );
}
