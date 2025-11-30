import React from 'react';
import { Head, Link, useForm } from '@inertiajs/react';
import Layout from '../../components/Layout';
import FlashMessages from '../../components/FlashMessages';

interface Config {
  id: number;
  name: string;
  base_url: string;
  model_name: string;
  system_prompt: string;
  temperature: number;
  max_tokens: number;
  timeout: number;
}

interface Props {
  title: string;
  config: Config | null;
  csrfToken?: string;
}

export default function LLMConfigForm({ title, config, csrfToken }: Props) {
  const isEdit = config !== null;
  const { data, setData, post, processing, errors } = useForm({
    name: config?.name || '',
    base_url: config?.base_url || '',
    api_key: '',
    model_name: config?.model_name || '',
    system_prompt: config?.system_prompt || '',
    temperature: config?.temperature || 0.7,
    max_tokens: config?.max_tokens || 1024,
    timeout: config?.timeout || 60,
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const url = isEdit ? `/admin/llm-configs/${config.id}` : '/admin/llm-configs';
    post(url, { headers: { 'X-CSRF-Token': csrfToken || '' } });
  };

  return (
    <Layout>
      <Head title={title} />
      <div className="max-w-2xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="md:flex md:items-center md:justify-between mb-6">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white">{title}</h2>
          <Link
            href="/admin/llm-configs"
            className="text-sm text-indigo-600 dark:text-indigo-400 hover:text-indigo-900"
          >
            Back to list
          </Link>
        </div>

        <FlashMessages />

        <form
          onSubmit={handleSubmit}
          className="space-y-6 bg-white dark:bg-gray-800 shadow px-4 py-5 sm:rounded-lg sm:p-6"
        >
          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Name
            </label>
            <input
              type="text"
              value={data.name}
              onChange={(e) => setData('name', e.target.value)}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              required
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Base URL
            </label>
            <input
              type="url"
              value={data.base_url}
              onChange={(e) => setData('base_url', e.target.value)}
              placeholder="http://localhost:1234"
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              required
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              API Key{' '}
              {isEdit && <span className="text-gray-400">(leave blank to keep existing)</span>}
            </label>
            <input
              type="password"
              value={data.api_key}
              onChange={(e) => setData('api_key', e.target.value)}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Model Name
            </label>
            <input
              type="text"
              value={data.model_name}
              onChange={(e) => setData('model_name', e.target.value)}
              placeholder="gpt-4"
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              required
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              System Prompt
            </label>
            <textarea
              value={data.system_prompt}
              onChange={(e) => setData('system_prompt', e.target.value)}
              rows={4}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            />
          </div>

          <div className="grid grid-cols-3 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Temperature
              </label>
              <input
                type="number"
                step="0.1"
                min="0"
                max="2"
                value={data.temperature}
                onChange={(e) => setData('temperature', parseFloat(e.target.value))}
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Max Tokens
              </label>
              <input
                type="number"
                min="1"
                value={data.max_tokens}
                onChange={(e) => setData('max_tokens', parseInt(e.target.value))}
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Timeout (s)
              </label>
              <input
                type="number"
                min="1"
                value={data.timeout}
                onChange={(e) => setData('timeout', parseInt(e.target.value))}
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              />
            </div>
          </div>

          <div className="flex justify-end">
            <button
              type="submit"
              disabled={processing}
              className="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
            >
              {processing ? 'Saving...' : isEdit ? 'Update' : 'Create'}
            </button>
          </div>
        </form>
      </div>
    </Layout>
  );
}
