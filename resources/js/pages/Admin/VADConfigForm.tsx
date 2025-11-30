import React from 'react';
import { Head, Link, useForm } from '@inertiajs/react';
import Layout from '../../components/Layout';
import FlashMessages from '../../components/FlashMessages';

interface Config {
  id: number;
  name: string;
  mode: number;
  silence_duration_ms: number;
  min_speech_duration_ms: number;
  max_speech_duration_ms: number;
}

interface Props {
  title: string;
  config: Config | null;
  csrfToken?: string;
}

export default function VADConfigForm({ title, config, csrfToken }: Props) {
  const isEdit = config !== null;
  const { data, setData, post, processing } = useForm({
    name: config?.name || '',
    mode: config?.mode || 3,
    silence_duration_ms: config?.silence_duration_ms || 1200,
    min_speech_duration_ms: config?.min_speech_duration_ms || 300,
    max_speech_duration_ms: config?.max_speech_duration_ms || 30000,
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const url = isEdit ? `/admin/vad-configs/${config.id}` : '/admin/vad-configs';
    post(url, { headers: { 'X-CSRF-Token': csrfToken || '' } });
  };

  return (
    <Layout>
      <Head title={title} />
      <div className="max-w-2xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="md:flex md:items-center md:justify-between mb-6">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white">{title}</h2>
          <Link
            href="/admin/vad-configs"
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
              Mode
            </label>
            <select
              value={data.mode}
              onChange={(e) => setData('mode', parseInt(e.target.value))}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            >
              <option value={0}>0 - Quality (least aggressive)</option>
              <option value={1}>1 - Low Bitrate</option>
              <option value={2}>2 - Aggressive</option>
              <option value={3}>3 - Very Aggressive (most aggressive)</option>
            </select>
            <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
              Higher modes are more aggressive at filtering non-speech
            </p>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Silence Duration (ms)
            </label>
            <input
              type="number"
              min="100"
              step="100"
              value={data.silence_duration_ms}
              onChange={(e) => setData('silence_duration_ms', parseInt(e.target.value))}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            />
            <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
              How long to wait after speech stops before ending
            </p>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Min Speech Duration (ms)
              </label>
              <input
                type="number"
                min="100"
                step="100"
                value={data.min_speech_duration_ms}
                onChange={(e) => setData('min_speech_duration_ms', parseInt(e.target.value))}
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Max Speech Duration (ms)
              </label>
              <input
                type="number"
                min="1000"
                step="1000"
                value={data.max_speech_duration_ms}
                onChange={(e) => setData('max_speech_duration_ms', parseInt(e.target.value))}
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
