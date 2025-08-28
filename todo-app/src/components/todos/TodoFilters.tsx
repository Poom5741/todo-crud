'use client';

import React from 'react';
import { Priority } from '@/types/api';
import Button from '@/components/ui/Button';
import { Filter, X } from 'lucide-react';
import { cn } from '@/utils/cn';

export interface TodoFiltersState {
  status: 'all' | 'completed' | 'pending';
  priority?: Priority;
  search: string;
}

interface TodoFiltersProps {
  filters: TodoFiltersState;
  onFiltersChange: (filters: TodoFiltersState) => void;
  totalCount: number;
  filteredCount: number;
}

const TodoFilters: React.FC<TodoFiltersProps> = ({
  filters,
  onFiltersChange,
  totalCount,
  filteredCount,
}) => {
  const handleStatusChange = (status: TodoFiltersState['status']) => {
    onFiltersChange({ ...filters, status });
  };

  const handlePriorityChange = (priority?: Priority) => {
    onFiltersChange({ ...filters, priority });
  };

  const handleSearchChange = (search: string) => {
    onFiltersChange({ ...filters, search });
  };

  const clearFilters = () => {
    onFiltersChange({
      status: 'all',
      priority: undefined,
      search: '',
    });
  };

  const hasActiveFilters = filters.status !== 'all' || filters.priority || filters.search;

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-4 space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-2">
          <Filter className="h-5 w-5 text-gray-500" />
          <h3 className="text-lg font-medium text-gray-900">Filters</h3>
        </div>
        
        {hasActiveFilters && (
          <Button
            variant="ghost"
            size="sm"
            onClick={clearFilters}
            className="text-gray-500 hover:text-gray-700"
          >
            <X className="h-4 w-4 mr-1" />
            Clear
          </Button>
        )}
      </div>

      {/* Search */}
      <div className="space-y-2">
        <label className="block text-sm font-medium text-gray-700">
          Search
        </label>
        <input
          type="text"
          value={filters.search}
          onChange={(e) => handleSearchChange(e.target.value)}
          placeholder="Search todos..."
          className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
        />
      </div>

      {/* Status Filter */}
      <div className="space-y-2">
        <label className="block text-sm font-medium text-gray-700">
          Status
        </label>
        <div className="flex space-x-2">
          {[
            { value: 'all', label: 'All' },
            { value: 'pending', label: 'Pending' },
            { value: 'completed', label: 'Completed' },
          ].map(({ value, label }) => (
            <Button
              key={value}
              variant={filters.status === value ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => handleStatusChange(value as TodoFiltersState['status'])}
              className={cn(
                'text-xs',
                filters.status === value && 'ring-2 ring-blue-500 ring-offset-1'
              )}
            >
              {label}
            </Button>
          ))}
        </div>
      </div>

      {/* Priority Filter */}
      <div className="space-y-2">
        <label className="block text-sm font-medium text-gray-700">
          Priority
        </label>
        <div className="flex space-x-2">
          <Button
            variant={!filters.priority ? 'primary' : 'secondary'}
            size="sm"
            onClick={() => handlePriorityChange(undefined)}
            className={cn(
              'text-xs',
              !filters.priority && 'ring-2 ring-blue-500 ring-offset-1'
            )}
          >
            All
          </Button>
          {[
            { value: 'high', label: 'High', color: 'text-red-600' },
            { value: 'medium', label: 'Medium', color: 'text-yellow-600' },
            { value: 'low', label: 'Low', color: 'text-green-600' },
          ].map(({ value, label, color }) => (
            <Button
              key={value}
              variant={filters.priority === value ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => handlePriorityChange(value as Priority)}
              className={cn(
                'text-xs',
                filters.priority === value && 'ring-2 ring-blue-500 ring-offset-1',
                filters.priority !== value && color
              )}
            >
              {label}
            </Button>
          ))}
        </div>
      </div>

      {/* Results Count */}
      <div className="pt-2 border-t border-gray-200">
        <p className="text-sm text-gray-600">
          Showing {filteredCount} of {totalCount} todos
          {hasActiveFilters && (
            <span className="text-blue-600 ml-1">(filtered)</span>
          )}
        </p>
      </div>
    </div>
  );
};

export default TodoFilters;