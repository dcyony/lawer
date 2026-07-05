import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "北京凯耀律师事务所 · 案件管理系统",
  description: "律所内部案件协作与管理平台",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}
