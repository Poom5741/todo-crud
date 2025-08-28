'use client';

import React from 'react';
import Header from './Header';
import { useAuth } from '@/contexts/AuthContext';

interface LayoutProps {
  children: React.ReactNode;
  showHeader?: boolean;
}

const Layout: React.FC<LayoutProps> = ({ children, showHeader = true }) => {
  const { user } = useAuth();

  return (
    <div className="min-h-screen bg-gray-50">
      {showHeader && user && <Header />}
      <main className={showHeader && user ? 'pt-0' : ''}>
        {children}
      </main>
    </div>
  );
};

export default Layout;