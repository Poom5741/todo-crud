'use client';

import React, { useState } from 'react';
import { Todo, Priority } from '@/types/api';
import { Card, CardContent } from '@/components/ui/Card';
import Button from '@/components/ui/Button';
import { Check, Edit, Trash2, Clock } from 'lucide-react';
import { cn } from '@/utils/cn';

interface TodoItemProps {
  todo: Todo;
  onToggle: (id: string) => void;
  onEdit: (todo: Todo) => void;
  onDelete: (id: string) => void;
}

const priorityColors: Record<Priority, string> = {
  low: 'bg-green-100 text-green-800 border-green-200',
  medium: 'bg-yellow-100 text-yellow-800 border-yellow-200',
  high: 'bg-red-100 text-red-800 border-red-200',
};

const priorityLabels: Record<Priority, string> = {
  low: 'Low',
  medium: 'Medium',
  high: 'High',
};

const TodoItem: React.FC<TodoItemProps> = ({ todo, onToggle, onEdit, onDelete }) => {
  const [isToggling, setIsToggling] = useState(false);

  const handleToggle = async () => {
    setIsToggling(true);
    try {
      await onToggle(todo.id);
    } finally {
      setIsToggling(false);
    }
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  return (
    <Card className={cn(
      'transition-all duration-200 hover:shadow-md',
      todo.completed && 'opacity-75'
    )}>
      <CardContent className="p-4">
        <div className="flex items-start justify-between space-x-4">
          <div className="flex items-start space-x-3 flex-1">
            {/* Toggle Button */}
            <Button
              variant="ghost"
              size="sm"
              onClick={handleToggle}
              disabled={isToggling}
              className={cn(
                'mt-1 p-1 h-6 w-6 rounded-full border-2 transition-colors',
                todo.completed
                  ? 'bg-green-500 border-green-500 text-white hover:bg-green-600'
                  : 'border-gray-300 hover:border-green-500'
              )}
            >
              {todo.completed && <Check className="h-3 w-3" />}
            </Button>

            {/* Todo Content */}
            <div className="flex-1 min-w-0">
              <h3 className={cn(
                'text-lg font-medium text-gray-900 mb-1',
                todo.completed && 'line-through text-gray-500'
              )}>
                {todo.title}
              </h3>
              
              {todo.description && (
                <p className={cn(
                  'text-gray-600 text-sm mb-2',
                  todo.completed && 'line-through text-gray-400'
                )}>
                  {todo.description}
                </p>
              )}

              <div className="flex items-center space-x-4 text-xs text-gray-500">
                {/* Priority Badge */}
                <span className={cn(
                  'inline-flex items-center px-2 py-1 rounded-full text-xs font-medium border',
                  priorityColors[todo.priority]
                )}>
                  {priorityLabels[todo.priority]}
                </span>

                {/* Created Date */}
                <div className="flex items-center space-x-1">
                  <Clock className="h-3 w-3" />
                  <span>{formatDate(todo.createdAt)}</span>
                </div>
              </div>
            </div>
          </div>

          {/* Action Buttons */}
          <div className="flex items-center space-x-2">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => onEdit(todo)}
              className="p-2 h-8 w-8"
            >
              <Edit className="h-4 w-4" />
            </Button>
            
            <Button
              variant="ghost"
              size="sm"
              onClick={() => onDelete(todo.id)}
              className="p-2 h-8 w-8 text-red-600 hover:text-red-700 hover:bg-red-50"
            >
              <Trash2 className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
};

export default TodoItem;