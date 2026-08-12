import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "AgentViz",
  description: "Framework-agnostic AI agent orchestration visualizer",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
