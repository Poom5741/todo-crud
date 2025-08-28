'use client';

import React, { useState, useEffect, useMemo } from 'react';
import { Todo, CreateTodoRequest, UpdateTodoRequest } from '@/types/api';
import { apiClient } from '@/services/api';
import TodoItem from './TodoItem';
import TodoForm from './TodoForm';
import TodoFilters, { TodoFiltersState } from './TodoFilters';
import Button from '@/components/ui/Button';
import { Plus, AlertCircle } from 'lucide-react';
import toast from 'react-hot-toast';

const TodoList: React.FC = () => {
  const [todos, setTodos] = useState<Todo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [editingTodo, setEditingTodo] = useState<Todo | null>(null);
  const [formLoading, setFormLoading] = useState(false);
  const [filters, setFilters] = useState<TodoFiltersState>({
    status: 'all',
    priority: undefined,
    search: '',
  });

  // Filter todos based on current filters
  const filteredTodos = useMemo(() => {
    return todos.filter((todo) => {
      // Status filter
      if (filters.status === 'completed' && !todo.completed) return false;
      if (filters.status === 'pending' && todo.completed) return false;

      // Priority filter
      if (filters.priority && todo.priority !== filters.priority) return false;

      // Search filter
      if (filters.search) {
        const searchLower = filters.search.toLowerCase();
        const titleMatch = todo.title.toLowerCase().includes(searchLower);
        const descriptionMatch = todo.description?.toLowerCase().includes(searchLower);
        if (!titleMatch && !descriptionMatch) return false;
      }

      return true;
    });
  }, [todos, filters]);

  // Load todos on component mount
  useEffect(() => {
    loadTodos();
  }, []);

  const loadTodos = async () => {
    try {
      setLoading(true);
      setError(null);
      const response = await apiClient.getTodos();
      setTodos(response.todos);
    } catch (err) {
      console.error('Load todos error:', err);
      setError('Failed to load todos');
      toast.error('Failed to load todos');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateTodo = async (data: CreateTodoRequest) => {
    try {
      setFormLoading(true);
      const response = await apiClient.createTodo(data);
      setTodos((prev) => [response, ...prev]);
      setShowForm(false);
      toast.success('Todo created successfully');
    } catch (err) {
      console.error('Create todo error:', err);
      toast.error('Failed to create todo');
      throw err;
    } finally {
      setFormLoading(false);
    }
  };

  const handleUpdateTodo = async (data: UpdateTodoRequest) => {
    if (!editingTodo) return;

    try {
      setFormLoading(true);
      const response = await apiClient.updateTodo(editingTodo.id, data);
      setTodos((prev) =>
        prev.map((todo) => (todo.id === editingTodo.id ? response : todo))
      );
      setEditingTodo(null);
      toast.success('Todo updated successfully');
    } catch (err) {
      console.error('Update todo error:', err);
      toast.error('Failed to update todo');
      throw err;
    } finally {
      setFormLoading(false);
    }
  };

  const handleToggleTodo = async (id: string) => {
    try {
      const response = await apiClient.toggleTodo(id);
      setTodos((prev) =>
        prev.map((todo) => (todo.id === id ? response : todo))
      );
      toast.success('Todo updated successfully');
    } catch (err) {
      console.error('Toggle todo error:', err);
      toast.error('Failed to update todo');
    }
  };

  const handleDeleteTodo = async (id: string) => {
    if (!confirm('Are you sure you want to delete this todo?')) {
      return;
    }

    try {
      await apiClient.deleteTodo(id);
      setTodos((prev) => prev.filter((todo) => todo.id !== id));
      toast.success('Todo deleted successfully');
    } catch (err) {
      console.error('Delete todo error:', err);
      toast.error('Failed to delete todo');
    }
  };

  const handleEditTodo = (todo: Todo) => {
    setEditingTodo(todo);
    setShowForm(false);
  };

  const handleCancelForm = () => {
    setShowForm(false);
    setEditingTodo(null);
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center min-h-64 space-y-4">
        <AlertCircle className="h-12 w-12 text-red-500" />
        <div className="text-center">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Error Loading Todos</h3>
          <p className="text-gray-600 mb-4">{error}</p>
          <Button onClick={loadTodos}>Try Again</Button>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">My Todos</h1>
          <p className="text-gray-600 mt-1">
            {todos.length === 0 ? 'No todos yet' : `${todos.length} total todos`}
          </p>
        </div>
        
        <Button
          onClick={() => setShowForm(true)}
          disabled={showForm || editingTodo !== null}
          className="flex items-center space-x-2"
        >
          <Plus className="h-4 w-4" />
          <span>Add Todo</span>
        </Button>
      </div>

      {/* Filters */}
      <TodoFilters
        filters={filters}
        onFiltersChange={setFilters}
        totalCount={todos.length}
        filteredCount={filteredTodos.length}
      />

      {/* Form */}
      {(showForm || editingTodo) && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <TodoForm
            todo={editingTodo || undefined}
            onSubmit={editingTodo ? handleUpdateTodo : handleCreateTodo}
            onCancel={handleCancelForm}
            isLoading={formLoading}
          />
        </div>
      )}

      {/* Todo List */}
      <div className="space-y-4">
        {filteredTodos.length === 0 ? (
          <div className="text-center py-12">
            <div className="text-gray-400 mb-4">
              <Plus className="h-16 w-16 mx-auto" />
            </div>
            <h3 className="text-lg font-medium text-gray-900 mb-2">
              {todos.length === 0 ? 'No todos yet' : 'No todos match your filters'}
            </h3>
            <p className="text-gray-600 mb-4">
              {todos.length === 0
                ? 'Create your first todo to get started'
                : 'Try adjusting your filters or search terms'}
            </p>
            {todos.length === 0 && (
              <Button onClick={() => setShowForm(true)}>
                <Plus className="h-4 w-4 mr-2" />
                Add Your First Todo
              </Button>
            )}
          </div>
        ) : (
          filteredTodos.map((todo) => (
            <TodoItem
              key={todo.id}
              todo={todo}
              onToggle={handleToggleTodo}
              onEdit={handleEditTodo}
              onDelete={handleDeleteTodo}
            />
          ))
        )}
      </div>
    </div>
  );
};

export default TodoList;
