'use client';

import React, { createContext, useContext, useEffect } from 'react';
import { Todo, TodoAction, TodoFilters, TodoStats } from '@/types/todo';
import { todoReducer } from '@/utils/todoReducer';
import { loadTodos, saveTodos } from '@/services/todoStorage';

interface TodoContextType {
  todos: Todo[];
  filters: TodoFilters;
  stats: TodoStats;
  dispatch: (action: TodoAction) => void;
  setFilters: (filters: TodoFilters) => void;
  addTodo: (todo: Omit<Todo, 'id' | 'createdAt' | 'updatedAt'>) => void;
  updateTodo: (id: string, updates: Partial<Todo>) => void;
  deleteTodo: (id: string) => void;
  toggleTodo: (id: string) => void;
  clearCompleted: () => void;
}

const TodoContext = createContext<TodoContextType | undefined>(undefined);

export const useTodos = () => {
  const context = useContext(TodoContext);
  if (context === undefined) {
    throw new Error('useTodos must be used within a TodoProvider');
  }
  return context;
};

interface TodoProviderProps {
  children: React.ReactNode;
}

export const TodoProvider: React.FC<TodoProviderProps> = ({ children }) => {
  const [todos, setTodos] = React.useState<Todo[]>([]);
  const [filters, setFilters] = React.useState<TodoFilters>({ status: 'all' });

  // Load todos from localStorage on mount
  useEffect(() => {
    const savedTodos = loadTodos();
    if (savedTodos.length > 0) {
      setTodos(savedTodos);
    }
  }, []);

  // Save todos to localStorage whenever todos change
  useEffect(() => {
    saveTodos(todos);
  }, [todos]);

  // Calculate stats
  const stats: TodoStats = React.useMemo(() => {
    const total = todos.length;
    const completed = todos.filter(todo => todo.completed).length;
    const active = total - completed;
    const overdue = todos.filter(todo => 
      !todo.completed && 
      todo.dueDate && 
      new Date(todo.dueDate) < new Date()
    ).length;

    return { total, completed, active, overdue };
  }, [todos]);

  // Action helpers
  const addTodo = (todoData: Omit<Todo, 'id' | 'createdAt' | 'updatedAt'>) => {
    const newTodo: Todo = {
      ...todoData,
      id: crypto.randomUUID(),
      createdAt: new Date(),
      updatedAt: new Date(),
    };
    setTodos((prev) => todoReducer(prev, { type: 'ADD_TODO', payload: newTodo }));
  };

  const updateTodo = (id: string, updates: Partial<Todo>) => {
    setTodos((prev) =>
      todoReducer(prev, {
        type: 'UPDATE_TODO',
        payload: {
          id,
          updates: {
            ...updates,
            updatedAt: new Date(),
          },
        },
      })
    );
  };

  const deleteTodo = (id: string) => {
    setTodos((prev) => todoReducer(prev, { type: 'DELETE_TODO', payload: id }));
  };

  const toggleTodo = (id: string) => {
    setTodos((prev) => todoReducer(prev, { type: 'TOGGLE_TODO', payload: id }));
  };

  const clearCompleted = () => {
    setTodos((prev) => todoReducer(prev, { type: 'CLEAR_COMPLETED' }));
  };

  const dispatch = (action: TodoAction) => {
    setTodos((prev) => todoReducer(prev, action));
  };

  const value: TodoContextType = {
    todos,
    filters,
    stats,
    dispatch,
    setFilters,
    addTodo,
    updateTodo,
    deleteTodo,
    toggleTodo,
    clearCompleted,
  };

  return (
    <TodoContext.Provider value={value}>
      {children}
    </TodoContext.Provider>
  );
};
