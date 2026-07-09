"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { AppHeader } from "@/components/layout/app-header";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  CONTACT_METHOD_LABELS,
  CONTACT_TARGET_LABELS,
  CREDIT_STATUS_LABELS,
  MEMBER_ROLE_LABELS,
  PARTY_TYPE_LABELS,
  caseStatusLabel,
  transitionActionLabel,
} from "@/lib/case-status";
import {
  createCaseEvent,
  createCommunication,
  downloadDocument,
  fetchCase,
  fetchCaseDocuments,
  fetchCaseEvents,
  fetchCaseMembers,
  fetchCaseParties,
  fetchCaseTransitions,
  fetchCommunications,
  fetchEnforcements,
  fetchMediations,
  fetchRepaymentPlans,
  recordInstallmentPayment,
  transitionCase,
  uploadCaseDocument,
} from "@/lib/api/cases";
import { formatAgencyFeeRate, formatDate, formatDateTime } from "@/lib/utils";
import type {
  CaseCommunication,
  CaseDetail,
  CaseEvent,
  CaseMember,
  CaseParty,
  CaseTransitionPayload,
  DocumentItem,
  EnforcementRecord,
  MediationRecord,
  RepaymentPlan,
} from "@/types/api";

const TABS = [
  { key: "overview", label: "概览" },
  { key: "communications", label: "沟通" },
  { key: "mediation", label: "调解/还款" },
  { key: "litigation", label: "诉讼" },
  { key: "enforcement", label: "执行" },
  { key: "documents", label: "文档" },
  { key: "timeline", label: "时间线" },
  { key: "members", label: "成员" },
  { key: "parties", label: "债务人" },
] as const;

type TabKey = (typeof TABS)[number]["key"];

function InfoRow({ label, value }: { label: string; value?: string | number | null }) {
  return (
    <div className="grid grid-cols-3 gap-2 py-1 text-sm">
      <span className="text-muted-foreground">{label}</span>
      <span className="col-span-2">{value ?? "-"}</span>
    </div>
  );
}

export default function CaseDetailPage() {
  const params = useParams();
  const caseId = Number(params.id);

  const [detail, setDetail] = useState<CaseDetail | null>(null);
  const [actions, setActions] = useState<string[]>([]);
  const [tab, setTab] = useState<TabKey>("overview");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [communications, setCommunications] = useState<CaseCommunication[]>([]);
  const [mediations, setMediations] = useState<MediationRecord[]>([]);
  const [repaymentPlans, setRepaymentPlans] = useState<RepaymentPlan[]>([]);
  const [enforcements, setEnforcements] = useState<EnforcementRecord[]>([]);
  const [documents, setDocuments] = useState<DocumentItem[]>([]);
  const [events, setEvents] = useState<CaseEvent[]>([]);
  const [members, setMembers] = useState<CaseMember[]>([]);
  const [parties, setParties] = useState<CaseParty[]>([]);

  const [transitionOpen, setTransitionOpen] = useState(false);
  const [activeAction, setActiveAction] = useState("");
  const [transitionForm, setTransitionForm] = useState<CaseTransitionPayload>({ action: "" });
  const [transitionLoading, setTransitionLoading] = useState(false);

  const [commFormOpen, setCommFormOpen] = useState(false);
  const [commForm, setCommForm] = useState({
    contact_target: "debtor",
    contact_method: "phone",
    communicated_at: new Date().toISOString().slice(0, 16),
    summary: "",
    notes: "",
  });

  const [docUploadOpen, setDocUploadOpen] = useState(false);
  const [docForm, setDocForm] = useState({ title: "", document_type: "other", file: null as File | null });

  const [eventFormOpen, setEventFormOpen] = useState(false);
  const [eventForm, setEventForm] = useState({
    title: "",
    content: "",
    occurred_at: new Date().toISOString().slice(0, 16),
  });

  const loadDetail = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await fetchCase(caseId);
      setDetail(data);
      try {
        const t = await fetchCaseTransitions(caseId);
        setActions(t.actions);
      } catch {
        setActions(data.available_actions ?? []);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [caseId]);

  useEffect(() => {
    if (!caseId || Number.isNaN(caseId)) return;
    loadDetail();
  }, [caseId, loadDetail]);

  useEffect(() => {
    if (!caseId || Number.isNaN(caseId)) return;
    const loaders: Record<TabKey, () => Promise<void>> = {
      overview: async () => undefined,
      communications: async () => {
        try {
          setCommunications(await fetchCommunications(caseId));
        } catch {
          setCommunications([]);
        }
      },
      mediation: async () => {
        try {
          const [m, r] = await Promise.all([fetchMediations(caseId), fetchRepaymentPlans(caseId)]);
          setMediations(m);
          setRepaymentPlans(r);
        } catch {
          setMediations([]);
          setRepaymentPlans([]);
        }
      },
      litigation: async () => undefined,
      enforcement: async () => {
        try {
          setEnforcements(await fetchEnforcements(caseId));
        } catch {
          setEnforcements([]);
        }
      },
      documents: async () => {
        try {
          setDocuments(await fetchCaseDocuments(caseId));
        } catch {
          setDocuments(detail?.recent_documents ?? []);
        }
      },
      timeline: async () => {
        try {
          setEvents(await fetchCaseEvents(caseId));
        } catch {
          setEvents(detail?.recent_events ?? []);
        }
      },
      members: async () => {
        try {
          setMembers(await fetchCaseMembers(caseId));
        } catch {
          setMembers(detail?.members ?? []);
        }
      },
      parties: async () => {
        try {
          setParties(await fetchCaseParties(caseId));
        } catch {
          setParties(detail?.parties ?? []);
        }
      },
    };
    loaders[tab]();
  }, [tab, caseId, detail]);

  function openTransition(action: string) {
    setActiveAction(action);
    setTransitionForm({ action });
    setTransitionOpen(true);
  }

  async function submitTransition() {
    setTransitionLoading(true);
    try {
      const updated = await transitionCase(caseId, transitionForm);
      setDetail(updated);
      setTransitionOpen(false);
      try {
        const t = await fetchCaseTransitions(caseId);
        setActions(t.actions);
      } catch {
        setActions(updated.available_actions ?? []);
      }
    } catch (e) {
      alert(e instanceof Error ? e.message : "操作失败");
    } finally {
      setTransitionLoading(false);
    }
  }

  async function submitCommunication() {
    try {
      await createCommunication(caseId, {
        ...commForm,
        communicated_at: new Date(commForm.communicated_at).toISOString(),
      });
      setCommFormOpen(false);
      setCommunications(await fetchCommunications(caseId));
    } catch (e) {
      alert(e instanceof Error ? e.message : "保存失败");
    }
  }

  async function submitDocument() {
    if (!docForm.file || !docForm.title) {
      alert("请填写标题并选择文件");
      return;
    }
    try {
      await uploadCaseDocument(caseId, docForm.file, docForm.title, docForm.document_type);
      setDocUploadOpen(false);
      setDocForm({ title: "", document_type: "other", file: null });
      setDocuments(await fetchCaseDocuments(caseId));
    } catch (e) {
      alert(e instanceof Error ? e.message : "上传失败");
    }
  }

  async function submitEvent() {
    try {
      await createCaseEvent(caseId, {
        title: eventForm.title,
        content: eventForm.content || undefined,
        occurred_at: new Date(eventForm.occurred_at).toISOString(),
      });
      setEventFormOpen(false);
      setEvents(await fetchCaseEvents(caseId));
    } catch (e) {
      alert(e instanceof Error ? e.message : "保存失败");
    }
  }

  async function handlePayInstallment(installmentId: number, amount: number) {
    try {
      await recordInstallmentPayment(installmentId, { paid_amount: amount });
      setRepaymentPlans(await fetchRepaymentPlans(caseId));
    } catch (e) {
      alert(e instanceof Error ? e.message : "登记失败");
    }
  }

  if (loading) {
    return (
      <div>
        <AppHeader title="案件详情" />
        <p className="p-6 text-muted-foreground">加载中…</p>
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div>
        <AppHeader title="案件详情" />
        <Alert className="m-6">{error ?? "案件不存在"}</Alert>
        <Link href="/cases" className="ml-6 text-sm text-primary hover:underline">
          返回列表
        </Link>
      </div>
    );
  }

  return (
    <div>
      <AppHeader title="案件详情" />
      <div className="space-y-4 p-6">
        <div className="flex flex-wrap items-center gap-3">
          <Link href="/cases" className="text-sm text-muted-foreground hover:text-foreground">
            ← 返回列表
          </Link>
          <h2 className="text-lg font-semibold">{detail.case_no}</h2>
          <Badge variant="secondary">{caseStatusLabel(detail.status)}</Badge>
          <span className="text-sm text-muted-foreground">{detail.title}</span>
        </div>

        <div className="flex flex-wrap gap-1 border-b">
          {TABS.map((t) => (
            <button
              key={t.key}
              type="button"
              onClick={() => setTab(t.key)}
              className={`px-4 py-2 text-sm ${
                tab === t.key
                  ? "border-b-2 border-primary font-medium text-primary"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>

        {tab === "overview" && (
          <div className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader className="pb-2 text-base font-medium">基础信息</CardHeader>
              <CardContent className="space-y-1">
                <InfoRow label="内部编号" value={detail.case_no} />
                <InfoRow label="法院案号" value={detail.court_case_no} />
                <InfoRow label="案件类型" value={detail.case_type} />
                <InfoRow label="案由" value={detail.cause_of_action} />
                <InfoRow label="债务人" value={detail.debtor?.name} />
                <InfoRow label="债务人编号" value={detail.debtor?.debtor_no} />
                <InfoRow label="主办律师" value={detail.lead_lawyer?.name} />
                <InfoRow label="委案时间" value={formatDate(detail.entrusted_at)} />
                <InfoRow label="代理费费率" value={formatAgencyFeeRate(detail.agency_fee_rate)} />
                <InfoRow label="创建时间" value={formatDateTime(detail.created_at)} />
                <InfoRow label="描述" value={detail.description} />
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2 text-base font-medium">状态操作</CardHeader>
              <CardContent>
                {actions.length === 0 ? (
                  <p className="text-sm text-muted-foreground">当前状态暂无可用操作</p>
                ) : (
                  <div className="flex flex-wrap gap-2">
                    {actions.map((action) => (
                      <Button key={action} size="sm" variant="outline" onClick={() => openTransition(action)}>
                        {transitionActionLabel(action)}
                      </Button>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
          </div>
        )}

        {tab === "communications" && (
          <Card>
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <span className="text-base font-medium">沟通记录</span>
              <Button size="sm" onClick={() => setCommFormOpen(true)}>
                新增沟通
              </Button>
            </CardHeader>
            <CardContent>
              {communications.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无沟通记录</p>
              ) : (
                <div className="space-y-3">
                  {communications.map((c) => (
                    <div key={c.id} className="rounded-md border p-3 text-sm">
                      <div className="mb-1 flex flex-wrap gap-2">
                        <Badge variant="secondary">
                          {CONTACT_TARGET_LABELS[c.contact_target] ?? c.contact_target}
                        </Badge>
                        <Badge variant="outline">
                          {CONTACT_METHOD_LABELS[c.contact_method] ?? c.contact_method}
                        </Badge>
                        <span className="text-muted-foreground">{formatDateTime(c.communicated_at)}</span>
                      </div>
                      <p>{c.summary}</p>
                      {c.notes && <p className="mt-1 text-muted-foreground">{c.notes}</p>}
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        )}

        {tab === "mediation" && (
          <div className="space-y-4">
            <Card>
              <CardHeader className="pb-2 text-base font-medium">调解记录</CardHeader>
              <CardContent>
                {mediations.length === 0 ? (
                  <p className="text-sm text-muted-foreground">暂无调解记录</p>
                ) : (
                  <div className="space-y-3">
                    {mediations.map((m) => (
                      <div key={m.id} className="rounded-md border p-3 text-sm">
                        <div className="mb-1 flex gap-2">
                          <Badge variant="secondary">{m.stage === "in_trial" ? "庭上调解" : "诉前调解"}</Badge>
                          <Badge variant={m.result === "success" ? "secondary" : "destructive"}>
                            {m.result === "success" ? "成功" : "失败"}
                          </Badge>
                          <span className="text-muted-foreground">{formatDate(m.mediated_at)}</span>
                        </div>
                        <p>{m.conclusion}</p>
                      </div>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2 text-base font-medium">还款计划</CardHeader>
              <CardContent>
                {repaymentPlans.length === 0 ? (
                  <p className="text-sm text-muted-foreground">暂无还款计划</p>
                ) : (
                  repaymentPlans.map((plan) => (
                    <div key={plan.id} className="mb-4 rounded-md border p-3">
                      <p className="mb-2 text-sm font-medium">
                        总额 ¥{plan.total_amount.toFixed(2)} · {plan.status === "active" ? "进行中" : "已完成"}
                      </p>
                      <table className="w-full text-sm">
                        <thead>
                          <tr className="border-b text-muted-foreground">
                            <th className="py-1 text-left">期次</th>
                            <th className="py-1 text-left">到期日</th>
                            <th className="py-1 text-left">金额</th>
                            <th className="py-1 text-left">状态</th>
                            <th className="py-1 text-left">操作</th>
                          </tr>
                        </thead>
                        <tbody>
                          {plan.installments?.map((inst) => (
                            <tr key={inst.id} className="border-b">
                              <td className="py-1">第 {inst.period_no} 期</td>
                              <td className="py-1">{formatDate(inst.due_date)}</td>
                              <td className="py-1">¥{inst.amount.toFixed(2)}</td>
                              <td className="py-1">{inst.status}</td>
                              <td className="py-1">
                                {inst.status !== "paid" && (
                                  <Button
                                    size="sm"
                                    variant="outline"
                                    onClick={() => handlePayInstallment(inst.id, inst.amount)}
                                  >
                                    登记还款
                                  </Button>
                                )}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  ))
                )}
              </CardContent>
            </Card>
          </div>
        )}

        {tab === "litigation" && (
          <Card>
            <CardHeader className="pb-2 text-base font-medium">诉讼信息</CardHeader>
            <CardContent className="space-y-1">
              <InfoRow label="法院" value={detail.court_name} />
              <InfoRow label="法院案号" value={detail.court_case_no} />
              <InfoRow label="立案日期" value={formatDate(detail.filing_date)} />
              <InfoRow label="主审法官" value={detail.judge_name} />
              <InfoRow label="庭审时间" value={formatDateTime(detail.trial_date)} />
            </CardContent>
          </Card>
        )}

        {tab === "enforcement" && (
          <Card>
            <CardHeader className="pb-2 text-base font-medium">执行记录</CardHeader>
            <CardContent>
              {enforcements.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无执行记录</p>
              ) : (
                <div className="space-y-3">
                  {enforcements.map((e) => (
                    <div key={e.id} className="rounded-md border p-3 text-sm">
                      <InfoRow label="执行案号" value={e.enforcement_court_case_no} />
                      <InfoRow label="法官" value={e.judge_name} />
                      <InfoRow label="措施" value={e.measure} />
                      <InfoRow label="结论" value={e.conclusion} />
                      <InfoRow label="创建时间" value={formatDateTime(e.created_at)} />
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        )}

        {tab === "documents" && (
          <Card>
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <span className="text-base font-medium">文档</span>
              <Button size="sm" onClick={() => setDocUploadOpen(true)}>
                上传文档
              </Button>
            </CardHeader>
            <CardContent>
              {documents.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无文档</p>
              ) : (
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-muted-foreground">
                      <th className="py-2 text-left">标题</th>
                      <th className="py-2 text-left">文件名</th>
                      <th className="py-2 text-left">类型</th>
                      <th className="py-2 text-left">上传时间</th>
                      <th className="py-2 text-left">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {documents.map((d) => (
                      <tr key={d.id} className="border-b">
                        <td className="py-2">{d.title}</td>
                        <td className="py-2">{d.file_name ?? d.original_name ?? "-"}</td>
                        <td className="py-2">{d.mime_type ?? d.document_type ?? "-"}</td>
                        <td className="py-2">{formatDateTime(d.created_at)}</td>
                        <td className="py-2">
                          <Button size="sm" variant="outline" onClick={() => downloadDocument(d.id).catch(() => alert("下载失败"))}>
                            下载
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
        )}

        {tab === "timeline" && (
          <Card>
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <span className="text-base font-medium">时间线</span>
              <Button size="sm" onClick={() => setEventFormOpen(true)}>
                添加事件
              </Button>
            </CardHeader>
            <CardContent>
              {events.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无事件</p>
              ) : (
                <div className="space-y-3">
                  {events.map((ev) => (
                    <div key={ev.id} className="border-l-2 border-primary pl-4 text-sm">
                      <p className="font-medium">{ev.title}</p>
                      <p className="text-xs text-muted-foreground">{formatDateTime(ev.occurred_at)}</p>
                      {ev.content && <p className="mt-1 text-muted-foreground">{ev.content}</p>}
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        )}

        {tab === "members" && (
          <Card>
            <CardHeader className="pb-2 text-base font-medium">案件成员</CardHeader>
            <CardContent>
              {members.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无成员</p>
              ) : (
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-muted-foreground">
                      <th className="py-2 text-left">姓名</th>
                      <th className="py-2 text-left">角色</th>
                      <th className="py-2 text-left">加入时间</th>
                    </tr>
                  </thead>
                  <tbody>
                    {members.map((m) => (
                      <tr key={m.id} className="border-b">
                        <td className="py-2">{m.user?.name ?? m.user_id}</td>
                        <td className="py-2">{MEMBER_ROLE_LABELS[m.role] ?? m.role}</td>
                        <td className="py-2">{formatDateTime(m.created_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
        )}

        {tab === "parties" && (
          <Card>
            <CardHeader className="pb-2 text-base font-medium">债务人</CardHeader>
            <CardContent>
              {parties.length === 0 ? (
                <p className="text-sm text-muted-foreground">暂无债务人信息</p>
              ) : (
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-muted-foreground">
                      <th className="py-2 text-left">姓名</th>
                      <th className="py-2 text-left">类型</th>
                      <th className="py-2 text-left">信用状态</th>
                      <th className="py-2 text-left">电话</th>
                      <th className="py-2 text-left">地址</th>
                    </tr>
                  </thead>
                  <tbody>
                    {parties.map((p) => (
                      <tr key={p.id} className="border-b">
                        <td className="py-2">{p.name}</td>
                        <td className="py-2">{PARTY_TYPE_LABELS[p.party_type] ?? p.party_type}</td>
                        <td className="py-2">{CREDIT_STATUS_LABELS[p.credit_status ?? "normal"] ?? p.credit_status}</td>
                        <td className="py-2">{p.phone ?? "-"}</td>
                        <td className="py-2">{p.address ?? "-"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
        )}
      </div>

      <Dialog
        open={transitionOpen}
        onClose={() => setTransitionOpen(false)}
        title={transitionActionLabel(activeAction)}
        className="max-w-lg"
      >
        <div className="space-y-3">
          {(activeAction === "filing_approved" || activeAction === "start_litigation") && (
            <>
              <div className="space-y-1">
                <Label>法院案号</Label>
                <Input
                  value={transitionForm.court_case_no ?? ""}
                  onChange={(e) => setTransitionForm((f) => ({ ...f, court_case_no: e.target.value }))}
                />
              </div>
              <div className="space-y-1">
                <Label>法院名称</Label>
                <Input
                  value={transitionForm.court_name ?? ""}
                  onChange={(e) => setTransitionForm((f) => ({ ...f, court_name: e.target.value }))}
                />
              </div>
              <div className="space-y-1">
                <Label>立案日期</Label>
                <Input
                  type="date"
                  value={transitionForm.filing_date ?? ""}
                  onChange={(e) => setTransitionForm((f) => ({ ...f, filing_date: e.target.value }))}
                />
              </div>
            </>
          )}
          {activeAction === "start_trial" && (
            <>
              <div className="space-y-1">
                <Label>主审法官</Label>
                <Input
                  value={transitionForm.judge_name ?? ""}
                  onChange={(e) => setTransitionForm((f) => ({ ...f, judge_name: e.target.value }))}
                />
              </div>
              <div className="space-y-1">
                <Label>庭审时间</Label>
                <Input
                  type="datetime-local"
                  value={transitionForm.trial_date?.slice(0, 16) ?? ""}
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      trial_date: new Date(e.target.value).toISOString(),
                    }))
                  }
                />
              </div>
            </>
          )}
          {(activeAction === "mediation_success" ||
            activeAction === "trial_mediation_success" ||
            activeAction === "trial_mediation_failed") && (
            <>
              <div className="space-y-1">
                <Label>调解结论</Label>
                <Input
                  value={transitionForm.mediation?.conclusion ?? ""}
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      mediation: { ...f.mediation, conclusion: e.target.value, mediated_at: f.mediation?.mediated_at },
                    }))
                  }
                />
              </div>
              <div className="space-y-1">
                <Label>调解日期</Label>
                <Input
                  type="date"
                  value={transitionForm.mediation?.mediated_at ?? ""}
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      mediation: { conclusion: f.mediation?.conclusion ?? "", mediated_at: e.target.value },
                    }))
                  }
                />
              </div>
            </>
          )}
          {activeAction === "create_repayment_plan" && (
            <>
              <div className="space-y-1">
                <Label>还款总额</Label>
                <Input
                  type="number"
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      repayment_plan: {
                        total_amount: Number(e.target.value),
                        start_date: f.repayment_plan?.start_date ?? new Date().toISOString().slice(0, 10),
                        installments: f.repayment_plan?.installments ?? [
                          { period_no: 1, due_date: new Date().toISOString().slice(0, 10), amount: Number(e.target.value) },
                        ],
                      },
                    }))
                  }
                />
              </div>
              <div className="space-y-1">
                <Label>起始日期</Label>
                <Input
                  type="date"
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      repayment_plan: {
                        total_amount: f.repayment_plan?.total_amount ?? 0,
                        start_date: e.target.value,
                        installments: f.repayment_plan?.installments ?? [],
                      },
                    }))
                  }
                />
              </div>
            </>
          )}
          {(activeAction === "enforcement_filed" || activeAction === "enforcement_close") && (
            <>
              <div className="space-y-1">
                <Label>执行案号</Label>
                <Input
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      enforcement: { ...f.enforcement, enforcement_court_case_no: e.target.value },
                    }))
                  }
                />
              </div>
              <div className="space-y-1">
                <Label>结论</Label>
                <Input
                  onChange={(e) =>
                    setTransitionForm((f) => ({
                      ...f,
                      enforcement: { ...f.enforcement, conclusion: e.target.value },
                    }))
                  }
                />
              </div>
            </>
          )}
          <div className="flex justify-end gap-2 pt-2">
            <Button variant="outline" onClick={() => setTransitionOpen(false)}>
              取消
            </Button>
            <Button onClick={submitTransition} disabled={transitionLoading}>
              {transitionLoading ? "提交中…" : "确认"}
            </Button>
          </div>
        </div>
      </Dialog>

      <Dialog open={commFormOpen} onClose={() => setCommFormOpen(false)} title="新增沟通记录">
        <div className="space-y-3">
          <div className="space-y-1">
            <Label>沟通对象</Label>
            <select
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
              value={commForm.contact_target}
              onChange={(e) => setCommForm((f) => ({ ...f, contact_target: e.target.value }))}
            >
              {Object.entries(CONTACT_TARGET_LABELS).map(([v, l]) => (
                <option key={v} value={v}>
                  {l}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-1">
            <Label>沟通方式</Label>
            <select
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
              value={commForm.contact_method}
              onChange={(e) => setCommForm((f) => ({ ...f, contact_method: e.target.value }))}
            >
              {Object.entries(CONTACT_METHOD_LABELS).map(([v, l]) => (
                <option key={v} value={v}>
                  {l}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-1">
            <Label>沟通时间</Label>
            <Input
              type="datetime-local"
              value={commForm.communicated_at}
              onChange={(e) => setCommForm((f) => ({ ...f, communicated_at: e.target.value }))}
            />
          </div>
          <div className="space-y-1">
            <Label>摘要</Label>
            <Input value={commForm.summary} onChange={(e) => setCommForm((f) => ({ ...f, summary: e.target.value }))} />
          </div>
          <div className="space-y-1">
            <Label>备注</Label>
            <Input value={commForm.notes} onChange={(e) => setCommForm((f) => ({ ...f, notes: e.target.value }))} />
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setCommFormOpen(false)}>
              取消
            </Button>
            <Button onClick={submitCommunication}>保存</Button>
          </div>
        </div>
      </Dialog>

      <Dialog open={docUploadOpen} onClose={() => setDocUploadOpen(false)} title="上传文档">
        <div className="space-y-3">
          <div className="space-y-1">
            <Label>标题</Label>
            <Input value={docForm.title} onChange={(e) => setDocForm((f) => ({ ...f, title: e.target.value }))} />
          </div>
          <div className="space-y-1">
            <Label>文档类型</Label>
            <Input
              value={docForm.document_type}
              onChange={(e) => setDocForm((f) => ({ ...f, document_type: e.target.value }))}
            />
          </div>
          <div className="space-y-1">
            <Label>文件</Label>
            <input
              type="file"
              className="block w-full text-sm"
              onChange={(e) => setDocForm((f) => ({ ...f, file: e.target.files?.[0] ?? null }))}
            />
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setDocUploadOpen(false)}>
              取消
            </Button>
            <Button onClick={submitDocument}>上传</Button>
          </div>
        </div>
      </Dialog>

      <Dialog open={eventFormOpen} onClose={() => setEventFormOpen(false)} title="添加时间线事件">
        <div className="space-y-3">
          <div className="space-y-1">
            <Label>标题</Label>
            <Input value={eventForm.title} onChange={(e) => setEventForm((f) => ({ ...f, title: e.target.value }))} />
          </div>
          <div className="space-y-1">
            <Label>内容</Label>
            <Input value={eventForm.content} onChange={(e) => setEventForm((f) => ({ ...f, content: e.target.value }))} />
          </div>
          <div className="space-y-1">
            <Label>发生时间</Label>
            <Input
              type="datetime-local"
              value={eventForm.occurred_at}
              onChange={(e) => setEventForm((f) => ({ ...f, occurred_at: e.target.value }))}
            />
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setEventFormOpen(false)}>
              取消
            </Button>
            <Button onClick={submitEvent}>保存</Button>
          </div>
        </div>
      </Dialog>
    </div>
  );
}
