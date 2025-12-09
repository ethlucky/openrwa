import { ThemeProvider } from "@/components/theme-provider"
import { Toaster } from "@/components/ui/sonner"
import { Web3Provider } from "@/components/providers/web3-provider"
import "./globals.css";

export default function RootLayout({
    children,
}: {
    children: React.ReactNode;
}) {
    return (
        <html lang="en" suppressHydrationWarning>
            <body>
                <ThemeProvider
                    attribute="class"
                    defaultTheme="system"
                    enableSystem
                    disableTransitionOnChange
                >
                    <Web3Provider>
                        {children}
                        <Toaster />
                    </Web3Provider>
                </ThemeProvider>
            </body>
        </html>
    );
}
