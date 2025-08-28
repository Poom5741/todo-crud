export interface Todo {
  id: string;
  title: string;
  description?: string;
  completed: boolean;
  priority: Priority;
  category?: string;
  createdAt: Date;
  updatedAt: Date;
  dueDate?: Date;
}

export type Priority = 'low' | 'medium' | 'high' | 'urgent';

export interface TodoFormData {
  title: string;
  description?: string;
  priority: Priority;
  category?: string;
  dueDate?: Date;
}

export interface TodoFilters {
  status?: 'all' | 'active' | 'completed';
  priority?: Priority;
  category?: string;
  search?: string;
}

export interface TodoStats {
  total: number;
  completed: number;
  active: number;
  overdue: number;
}

export type TodoAction =
  | { type: 'ADD_TODO'; payload: Todo }
  | { type: 'UPDATE_TODO'; payload: { id: string; updates: Partial<Todo> } }
  | { type: 'DELETE_TODO'; payload: string }
  | { type: 'TOGGLE_TODO'; payload: string }
  | { type: 'SET_TODOS'; payload: Todo[] }
  | { type: 'CLEAR_COMPLETED' };