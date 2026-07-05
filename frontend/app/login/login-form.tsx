"use client";

import { useState } from "react";
import Image from "next/image";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { ApiError, login } from "@/lib/api";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

const loginSchema = z.object({
  email: z.string().email("请输入有效邮箱"),
  password: z.string().min(6, "密码至少 6 位"),
});

type LoginFormValues = z.infer<typeof loginSchema>;

export default function LoginForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: "", password: "" },
  });

  const onSubmit = async (values: LoginFormValues) => {
    setError(null);
    setLoading(true);
    try {
      await login(values.email, values.password);
      const redirect = searchParams.get("redirect") || "/dashboard";
      router.replace(redirect);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.code === 40100 || err.message.includes("unauthorized") ? "邮箱或密码错误" : err.message);
      } else {
        setError("登录失败，请检查网络或稍后重试");
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen">
      <section className="hidden w-[45%] flex-col justify-between bg-brand-deep p-12 text-white lg:flex">
        <div>
          <div className="inline-block rounded-lg bg-white p-4">
            <Image src="/kaiyao-logo.png" alt="北京凯耀律师事务所" width={280} height={96} className="h-20 w-auto object-contain" priority />
          </div>
          <p className="mt-3 text-sm text-slate-400">案件管理系统</p>
        </div>

        <div className="space-y-4">
          <h2 className="text-4xl font-bold leading-tight">以科技赋能正义</h2>
          <p className="text-lg font-semibold text-blue-400">严谨 · 高效 · 绝对安全</p>
          <p className="max-w-md text-sm leading-7 text-slate-400">
            面向律所内部案件协作，数据加密存储，关键操作全程审计，符合合规要求。
          </p>
        </div>

        <p className="text-xs text-slate-500">© 2026 北京凯耀律师事务所</p>
      </section>

      <section className="flex flex-1 items-center justify-center bg-white px-6 py-12">
        <div className="w-full max-w-md space-y-8">
          <div className="space-y-2 lg:hidden">
            <div className="inline-block rounded-lg bg-white p-3 shadow-sm ring-1 ring-border">
              <Image src="/kaiyao-logo.png" alt="北京凯耀律师事务所" width={220} height={72} className="h-16 w-auto object-contain" priority />
            </div>
          </div>

          <div>
            <h1 className="text-3xl font-bold">欢迎回来</h1>
            <p className="mt-2 text-sm text-muted-foreground">请使用北京凯耀律师事务所内网合规账号登录</p>
          </div>

          <form className="space-y-5" onSubmit={handleSubmit(onSubmit)}>
            <div className="space-y-2">
              <Label htmlFor="email">邮箱 / 账号</Label>
              <Input id="email" type="email" autoComplete="username" placeholder="admin@example.com" {...register("email")} />
              {errors.email && <p className="text-sm text-destructive">{errors.email.message}</p>}
            </div>

            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label htmlFor="password">登录密码</Label>
                <Link href="#" className="text-sm text-brand-primary hover:underline">
                  忘记密码?
                </Link>
              </div>
              <Input id="password" type="password" autoComplete="current-password" {...register("password")} />
              {errors.password && <p className="text-sm text-destructive">{errors.password.message}</p>}
            </div>

            <Alert>
              <p className="text-sm leading-6">敏感数据保护：当前为非内网环境，登录后将记录 IP 与操作审计日志。</p>
            </Alert>

            {error && <p className="text-sm text-destructive">{error}</p>}

            <Button type="submit" className="h-12 w-full text-base" disabled={loading}>
              {loading ? "登录中…" : "安全登录"}
            </Button>
          </form>

          <div className="flex justify-between text-xs text-muted-foreground">
            <span>技术支持：系统管理员</span>
            <Link href="#" className="text-brand-primary hover:underline">
              安全说明
            </Link>
          </div>
        </div>
      </section>
    </div>
  );
}
