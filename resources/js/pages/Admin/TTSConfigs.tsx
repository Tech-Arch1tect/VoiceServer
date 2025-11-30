import React from 'react';
import { Head, Link, router } from '@inertiajs/react';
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
  created_at: string;
}

interface Props {
  title: string;
  configs: Config[];
  csrfToken?: string;
}

export default function TTSConfigs({ title, configs, csrfToken }: Props) {
  const handleDelete = (id: number, name: string) => {
    if (confirm(`Are you sure you want to delete "${name}"?`)) {
      router.post(
        `/admin/tts-configs/${id}/delete`,
        {},
        {
          headers: { 'X-CSRF-Token': csrfToken || '' },
        }
      );
    }
  };

  return (
    <Layout>
      <Head title={title} />
      <div className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="md:flex md:items-center md:justify-between">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white">{title}</h2>
          <Link
            href="/admin/tts-configs/create"
            className="mt-4 md:mt-0 inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700"
          >
            Add Configuration
          </Link>
        </div>

        <FlashMessages />

        <div className="mt-8 overflow-hidden shadow ring-1 ring-black ring-opacity-5 md:rounded-lg">
          <table className="min-w-full divide-y divide-gray-300 dark:divide-gray-600">
            <thead className="bg-gray-50 dark:bg-gray-800">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">
                  Name
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">
                  Model
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">
                  Voice
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase">
                  Speed
                </th>
                <th className="relative px-6 py-3">
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody className="bg-white dark:bg-gray-900 divide-y divide-gray-200 dark:divide-gray-700">
              {configs.map((config) => (
                <tr key={config.id}>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div className="text-sm font-medium text-gray-900 dark:text-white">
                      {config.name}
                    </div>
                    <div className="text-sm text-gray-500 dark:text-gray-400">
                      {config.base_url}
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                    {config.model_name}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                    {config.voice}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                    {config.speed}x
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                    <Link
                      href={`/admin/tts-configs/${config.id}/edit`}
                      className="text-indigo-600 dark:text-indigo-400 hover:text-indigo-900"
                    >
                      Edit
                    </Link>
                    <button
                      onClick={() => handleDelete(config.id, config.name)}
                      className="text-red-600 dark:text-red-400 hover:text-red-900"
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {configs.length === 0 && (
            <div className="text-center py-12 text-sm text-gray-500 dark:text-gray-400">
              No configurations yet.{' '}
              <Link
                href="/admin/tts-configs/create"
                className="text-indigo-600 dark:text-indigo-400"
              >
                Add your first one
              </Link>
            </div>
          )}
        </div>
      </div>
    </Layout>
  );
}
