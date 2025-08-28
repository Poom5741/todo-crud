import { Todo, TodoAction } from '@/types/todo';

export function todoReducer(state: Todo[], action: TodoAction): Todo[] {
  switch (action.type) {
    case 'ADD_TODO':
      return [action.payload, ...state];
    case 'UPDATE_TODO':
      return state.map((t) =>
        t.id === action.payload.id ? { ...t, ...action.payload.updates } : t
      );
    case 'DELETE_TODO':
      return state.filter((t) => t.id !== action.payload);
    case 'TOGGLE_TODO':
      return state.map((t) =>
        t.id === action.payload
          ? { ...t, completed: !t.completed, updatedAt: new Date() }
          : t
      );
    case 'SET_TODOS':
      return [...action.payload];
    case 'CLEAR_COMPLETED':
      return state.filter((t) => !t.completed);
    default:
      return state;
  }
}
