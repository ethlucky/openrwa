"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { ArrowRight, Building2, Lock, ShieldCheck, TrendingUp, Users, Wallet } from "lucide-react";
import { ConnectButton, useConnectModal } from '@rainbow-me/rainbowkit';
import { useAccount } from 'wagmi';
import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { loginWithWallet } from "@/lib/api";
import { toast } from "sonner";

export default function Home() {
  const { address, isConnected } = useAccount();
  const { openConnectModal } = useConnectModal();
  const router = useRouter();

  useEffect(() => {
    if (isConnected && address) {
      handleLogin(address);
    }
  }, [isConnected, address]);

  const handleLogin = async (walletAddress: string) => {
    try {
      await loginWithWallet(walletAddress);
      // toast.success("Logged in successfully");
    } catch (error) {
      console.error("Login failed:", error);
      toast.error("Failed to login/register");
    }
  };

  const handleRoleClick = (e: React.MouseEvent, href: string) => {
    if (!isConnected) {
      e.preventDefault();
      openConnectModal?.();
    } else {
      // Allow default navigation
    }
  };

  return (
    <div className="flex min-h-screen flex-col bg-background text-foreground">
      {/* Header */}
      <header className="absolute top-0 left-0 right-0 z-50 flex items-center justify-between px-6 py-6 md:px-12">
        <div className="flex items-center gap-2">
          <div className="h-8 w-8 rounded-lg bg-blue-600 flex items-center justify-center">
            <Building2 className="h-5 w-5 text-white" />
          </div>
          <span className="text-xl font-bold tracking-tight">RWA Platform</span>
        </div>
        <div className="flex items-center gap-4">
          <ConnectButton showBalance={false} accountStatus="address" chainStatus="icon" />
        </div>
      </header>

      {/* Hero Section */}
      <section className="relative flex flex-col items-center justify-center px-4 py-32 text-center lg:py-48 overflow-hidden">
        <div className="absolute inset-0 -z-10 h-full w-full bg-white dark:bg-black bg-[radial-gradient(#e5e7eb_1px,transparent_1px)] [background-size:16px_16px] [mask-image:radial-gradient(ellipse_50%_50%_at_50%_50%,#000_70%,transparent_100%)] dark:bg-[radial-gradient(#1f2937_1px,transparent_1px)]"></div>
        <div className="absolute top-0 z-[-2] h-screen w-screen bg-neutral-950 bg-[radial-gradient(ellipse_80%_80%_at_50%_-20%,rgba(120,119,198,0.3),rgba(255,255,255,0))]"></div>

        <div className="mb-8 inline-flex items-center rounded-full border border-blue-200 bg-blue-50/50 px-3 py-1 text-sm text-blue-600 backdrop-blur-sm dark:border-blue-900 dark:bg-blue-900/30 dark:text-blue-400">
          <span className="flex h-2 w-2 rounded-full bg-blue-600 mr-2 animate-pulse"></span>
          RWA Platform V1.0 Live
        </div>

        <h1 className="max-w-5xl text-5xl font-extrabold tracking-tight sm:text-6xl md:text-7xl lg:text-8xl bg-clip-text text-transparent bg-gradient-to-b from-neutral-800 via-neutral-950 to-neutral-600 dark:from-neutral-100 dark:via-neutral-200 dark:to-neutral-500 mb-8">
          The Future of <br className="hidden sm:block" />
          <span className="text-blue-600 dark:text-blue-500">Real Estate</span> Investment
        </h1>

        <p className="max-w-2xl text-lg text-muted-foreground sm:text-xl mb-12 leading-relaxed">
          Tokenize, trade, and manage real-world assets with blockchain transparency.
          Compliance-first infrastructure for the modern financial ecosystem.
        </p>

        <div className="flex flex-col gap-4 sm:flex-row justify-center w-full sm:w-auto">
          <Button size="lg" className="h-14 px-8 text-lg rounded-full shadow-lg shadow-blue-500/20" onClick={(e) => handleRoleClick(e, '/investor')} asChild>
            <Link href="/investor">
              Start Investing <ArrowRight className="ml-2 h-5 w-5" />
            </Link>
          </Button>
          <Button size="lg" variant="outline" className="h-14 px-8 text-lg rounded-full backdrop-blur-sm bg-background/50 hover:bg-background/80" onClick={(e) => handleRoleClick(e, '/issuer')} asChild>
            <Link href="/issuer">
              Tokenize Asset
            </Link>
          </Button>
        </div>
      </section>

      {/* Features Grid */}
      <section className="container mx-auto px-4 py-24">
        <div className="grid gap-8 md:grid-cols-3">
          <FeatureCard
            icon={<ShieldCheck className="h-10 w-10 text-blue-500" />}
            title="Regulatory Compliance"
            description="Built-in KYC/AML checks and whitelisting ensure all transactions meet global regulatory standards."
          />
          <FeatureCard
            icon={<TrendingUp className="h-10 w-10 text-green-500" />}
            title="Instant Liquidity"
            description="Trade fractionalized real estate tokens 24/7 on our secondary market with instant settlement."
          />
          <FeatureCard
            icon={<Lock className="h-10 w-10 text-purple-500" />}
            title="Bank-Grade Security"
            description="Assets are secured by multi-signature wallets and audited smart contracts."
          />
        </div>
      </section>

      {/* Role Selection */}
      <section className="bg-muted/30 py-32 dark:bg-muted/10 border-t border-b">
        <div className="container mx-auto px-4">
          <div className="mb-20 text-center max-w-2xl mx-auto">
            <h2 className="text-3xl font-bold tracking-tight sm:text-4xl mb-6">Choose Your Path</h2>
            <p className="text-lg text-muted-foreground">Select your role to access the dedicated portal. Each portal provides specialized tools tailored to your needs.</p>
          </div>

          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
            <RoleCard
              href="/investor"
              icon={<Wallet className="h-8 w-8" />}
              title="Investor"
              description="Browse assets, manage portfolio, and claim yields."
              color="bg-blue-500/10 text-blue-600 dark:text-blue-400"
              onRoleClick={handleRoleClick}
            />
            <RoleCard
              href="/issuer"
              icon={<Building2 className="h-8 w-8" />}
              title="Issuer"
              description="Tokenize properties, raise capital, and manage SPVs."
              color="bg-purple-500/10 text-purple-600 dark:text-purple-400"
              onRoleClick={handleRoleClick}
            />
            <RoleCard
              href="/custodian"
              icon={<Lock className="h-8 w-8" />}
              title="Custodian"
              description="Verify assets, manage escrow, and sign transactions."
              color="bg-orange-500/10 text-orange-600 dark:text-orange-400"
              onRoleClick={handleRoleClick}
            />
            <RoleCard
              href="/admin"
              icon={<Users className="h-8 w-8" />}
              title="Admin"
              description="Oversee platform operations, compliance, and users."
              color="bg-green-500/10 text-green-600 dark:text-green-400"
              onRoleClick={handleRoleClick}
            />
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="py-12 text-center text-sm text-muted-foreground bg-background">
        <div className="container mx-auto px-4 flex flex-col items-center justify-between gap-6 sm:flex-row">
          <div className="flex items-center gap-2">
            <div className="h-6 w-6 rounded bg-muted flex items-center justify-center">
              <Building2 className="h-3 w-3" />
            </div>
            <span className="font-semibold text-foreground">RWA Platform</span>
          </div>
          <p>&copy; 2024 RWA Platform. All rights reserved.</p>
          <div className="flex gap-8">
            <Link href="#" className="hover:text-foreground transition-colors">Terms</Link>
            <Link href="#" className="hover:text-foreground transition-colors">Privacy</Link>
            <Link href="#" className="hover:text-foreground transition-colors">Contact</Link>
          </div>
        </div>
      </footer>
    </div>
  );
}

function FeatureCard({ icon, title, description }: { icon: React.ReactNode; title: string; description: string }) {
  return (
    <div className="group rounded-2xl border bg-card p-8 shadow-sm transition-all hover:shadow-md hover:-translate-y-1">
      <div className="mb-6 inline-flex rounded-xl bg-muted p-3">
        {icon}
      </div>
      <h3 className="mb-3 text-xl font-semibold">{title}</h3>
      <p className="text-muted-foreground leading-relaxed">{description}</p>
    </div>
  );
}

function RoleCard({ href, icon, title, description, color, onRoleClick }: { href: string; icon: React.ReactNode; title: string; description: string; color: string; onRoleClick: (e: React.MouseEvent, href: string) => void }) {
  return (
    <Link href={href} onClick={(e) => onRoleClick(e, href)} className="group relative overflow-hidden rounded-2xl border bg-card p-6 transition-all hover:shadow-lg hover:border-primary/50">
      <div className={`mb-4 inline-flex rounded-xl p-3 ${color}`}>
        {icon}
      </div>
      <h3 className="mb-2 text-xl font-bold group-hover:text-primary transition-colors flex items-center gap-2">
        {title}
        <ArrowRight className="h-4 w-4 opacity-0 -translate-x-2 transition-all group-hover:opacity-100 group-hover:translate-x-0" />
      </h3>
      <p className="text-sm text-muted-foreground">{description}</p>
      <div className="absolute inset-0 bg-gradient-to-r from-transparent via-transparent to-primary/5 opacity-0 transition-opacity group-hover:opacity-100" />
    </Link>
  );
}
