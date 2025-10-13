import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Notes Sharing App",
  description: "Share your notes with the world",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
