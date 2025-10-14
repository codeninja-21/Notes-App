import "./globals.css";

export const metadata = {
  title: "Private Notes App",
  description: "Your private notes application",
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
