import React from 'react';
import { Head, Link, useForm } from '@inertiajs/react';
import Layout from '../../components/Layout';
import FlashMessages from '../../components/FlashMessages';

interface Config {
  id: number;
  name: string;
  base_url: string;
  model_name: string;
  voice: string;
  speed: number;
  timeout: number;
}

interface Props {
  title: string;
  config: Config | null;
  csrfToken?: string;
}

export default function TTSConfigForm({ title, config, csrfToken }: Props) {
  const isEdit = config !== null;
  const { data, setData, post, processing } = useForm({
    name: config?.name || '',
    base_url: config?.base_url || '',
    api_key: '',
    model_name: config?.model_name || 'tts-1',
    voice: config?.voice || 'alloy',
    speed: config?.speed || 1.0,
    timeout: config?.timeout || 30,
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const url = isEdit ? `/admin/tts-configs/${config.id}` : '/admin/tts-configs';
    post(url, { headers: { 'X-CSRF-Token': csrfToken || '' } });
  };

  return (
    <Layout>
      <Head title={title} />
      <div className="max-w-2xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="md:flex md:items-center md:justify-between mb-6">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white">{title}</h2>
          <Link
            href="/admin/tts-configs"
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
              placeholder="http://localhost:8880"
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
              placeholder="tts-1"
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            />
          </div>

          <div className="grid grid-cols-3 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Voice
              </label>
              <input
                type="text"
                value={data.voice}
                onChange={(e) => setData('voice', e.target.value)}
                placeholder="alloy"
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Speed
              </label>
              <input
                type="number"
                step="0.1"
                min="0.25"
                max="4"
                value={data.speed}
                onChange={(e) => setData('speed', parseFloat(e.target.value))}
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
