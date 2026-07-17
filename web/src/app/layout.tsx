import type { FC, PropsWithChildren } from "react";
import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import { ApolloWrapper } from "@/context/ApolloWrapper";
import { SiteHeader } from "@/components/SiteHeader";
import "./globals.css";

const GEIST_SANS = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const GEIST_MONO = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Wiki",
  description: "A self-hostable wiki.",
};

const RootLayout: FC<PropsWithChildren> = ({ children }) => {
  return (
    <html
      lang="en"
      className={`${GEIST_SANS.variable} ${GEIST_MONO.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <ApolloWrapper>
          <SiteHeader />
          {children}
        </ApolloWrapper>
      </body>
    </html>
  );
};

export default RootLayout;
