'use client';

import { useTranslations } from 'next-intl';
import { WalletButton } from './WalletButton';
import { LanguageSwitcher } from './LanguageSwitcher';
import Link from 'next/link';
import { useParams, usePathname } from 'next/navigation';
import { cn } from '@/lib/utils';
import { useState } from 'react';
import { Menu, X } from 'lucide-react';
import { Button } from './ui/button';

export function Header() {
  const t = useTranslations('Header');
  const params = useParams();
  const pathname = usePathname();
  const locale = params.locale as string;
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const isCreatePage = pathname === `/${locale}` || pathname === `/${locale}/create-api`;
  const isApisPage = pathname === `/${locale}/apis`;
  const isApiKeysPage = pathname === `/${locale}/api-keys`;

  return (
    <header className="sticky top-0 z-50 border-b backdrop-blur-md bg-background/80 supports-[backdrop-filter]:bg-background/60">
      <div className="container mx-auto px-4 py-3">
        <div className="flex items-center justify-between">
          {/* Logo */}
          <Link href={`/${locale}`} className="shrink-0">
            <h1 className="text-lg md:text-xl font-bold hover:text-primary transition-colors cursor-pointer">
              {t('title')}
            </h1>
          </Link>
          
          {/* Desktop Navigation */}
          <nav className="hidden md:flex items-center gap-1">
            <Link
              href={`/${locale}`}
              className={cn(
                "px-3 py-2 rounded-md text-sm font-medium transition-colors",
                isCreatePage
                  ? "bg-primary text-primary-foreground"
                  : "hover:bg-accent hover:text-accent-foreground"
              )}
            >
              {t('createApi')}
            </Link>
            <Link
              href={`/${locale}/apis`}
              className={cn(
                "px-3 py-2 rounded-md text-sm font-medium transition-colors",
                isApisPage
                  ? "bg-primary text-primary-foreground"
                  : "hover:bg-accent hover:text-accent-foreground"
              )}
            >
              {t('viewApis')}
            </Link>
            <Link
              href={`/${locale}/api-keys`}
              className={cn(
                "px-3 py-2 rounded-md text-sm font-medium transition-colors",
                isApiKeysPage
                  ? "bg-primary text-primary-foreground"
                  : "hover:bg-accent hover:text-accent-foreground"
              )}
            >
              {t('apiKeys')}
            </Link>
          </nav>
          
          {/* Desktop Actions */}
          <div className="hidden md:flex items-center gap-2">
            <LanguageSwitcher />
            <WalletButton />
          </div>

          {/* Mobile Menu Button */}
          <Button
            variant="ghost"
            size="sm"
            className="md:hidden"
            onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
          >
            {mobileMenuOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
          </Button>
        </div>

        {/* Mobile Menu */}
        {mobileMenuOpen && (
          <div className="md:hidden mt-4 pb-4 space-y-3 border-t pt-4">
            <nav className="flex flex-col gap-2">
              <Link
                href={`/${locale}`}
                onClick={() => setMobileMenuOpen(false)}
                className={cn(
                  "px-3 py-2 rounded-md text-sm font-medium transition-colors",
                  isCreatePage
                    ? "bg-primary text-primary-foreground"
                    : "hover:bg-accent hover:text-accent-foreground"
                )}
              >
                {t('createApi')}
              </Link>
              <Link
                href={`/${locale}/apis`}
                onClick={() => setMobileMenuOpen(false)}
                className={cn(
                  "px-3 py-2 rounded-md text-sm font-medium transition-colors",
                  isApisPage
                    ? "bg-primary text-primary-foreground"
                    : "hover:bg-accent hover:text-accent-foreground"
                )}
              >
                {t('viewApis')}
              </Link>
              <Link
                href={`/${locale}/api-keys`}
                onClick={() => setMobileMenuOpen(false)}
                className={cn(
                  "px-3 py-2 rounded-md text-sm font-medium transition-colors",
                  isApiKeysPage
                    ? "bg-primary text-primary-foreground"
                    : "hover:bg-accent hover:text-accent-foreground"
                )}
              >
                {t('apiKeys')}
              </Link>
            </nav>
            <div className="flex flex-col gap-2 pt-2 border-t">
              <LanguageSwitcher />
              <WalletButton />
            </div>
          </div>
        )}
      </div>
    </header>
  );
}
