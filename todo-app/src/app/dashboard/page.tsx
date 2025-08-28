'use client';

import React from 'react';
import TodoList from '@/components/todos/TodoList';
import ProtectedRoute from '@/components/auth/ProtectedRoute';
import Layout from '@/components/layout/Layout';

const DashboardPage: React.FC = () => {
  return (
    <ProtectedRoute requireAuth={true}>
      <Layout>
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <TodoList />
        </div>
      </Layout>
    </ProtectedRoute>
  );
};

export default DashboardPage;