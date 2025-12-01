import React from 'react';
import { Head, Link, useForm } from '@inertiajs/react';
import Layout from '../../components/Layout';
import FlashMessages from '../../components/FlashMessages';

interface Config {
  id: number;
  name: string;
  transport: string;
  command?: string;
  args?: string;
  url?: string;
  connect_timeout: number;
  enabled: boolean;
}

interface Props {
  title: string;
  config: Config | null;
  csrfToken?: string;
}

export default function MCPServerForm({ title, config, csrfToken }: Props) {
  const isEdit = config !== null;
  const { data, setData, post, processing } = useForm({
    name: config?.name || '',
    transport: config?.transport || 'stdio',
    command: config?.command || '',
    args: config?.args || '',
    env: '',
    url: config?.url || '',
    headers: '',
    connect_timeout: config?.connect_timeout || 30,
    enabled: config?.enabled ?? true,
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const url = isEdit ? `/admin/mcp-servers/${config.id}` : '/admin/mcp-servers';
    post(url, { headers: { 'X-CSRF-Token': csrfToken || '' } });
  };

  return (
    <Layout>
      <Head title={title} />
      <div className="max-w-2xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="md:flex md:items-center md:justify-between mb-6">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white">{title}</h2>
          <Link
            href="/admin/mcp-servers"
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
              placeholder="my-mcp-server"
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
              required
            />
            <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
              Unique identifier for this MCP server
            </p>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Transport Type
            </label>
            <select
              value={data.transport}
              onChange={(e) => setData('transport', e.target.value)}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            >
              <option value="stdio">Stdio (subprocess)</option>
              <option value="http">HTTP (SSE)</option>
            </select>
          </div>

          {data.transport === 'stdio' && (
            <>
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Command
                </label>
                <input
                  type="text"
                  value={data.command}
                  onChange={(e) => setData('command', e.target.value)}
                  placeholder="npx"
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                  required={data.transport === 'stdio'}
                />
                <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  The command to execute (e.g., npx, node, python)
                </p>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Arguments (JSON array)
                </label>
                <input
                  type="text"
                  value={data.args}
                  onChange={(e) => setData('args', e.target.value)}
                  placeholder='["@modelcontextprotocol/server-example"]'
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm font-mono text-xs"
                />
                <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  Command arguments as a JSON array
                </p>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Environment Variables (JSON object){' '}
                  {isEdit && <span className="text-gray-400">(leave blank to keep existing)</span>}
                </label>
                <textarea
                  value={data.env}
                  onChange={(e) => setData('env', e.target.value)}
                  placeholder='{"API_KEY": "your-key", "DEBUG": "true"}'
                  rows={3}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm font-mono text-xs"
                />
                <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  Environment variables to pass to the subprocess
                </p>
              </div>
            </>
          )}

          {data.transport === 'http' && (
            <>
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  URL
                </label>
                <input
                  type="url"
                  value={data.url}
                  onChange={(e) => setData('url', e.target.value)}
                  placeholder="http://localhost:8080/sse"
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                  required={data.transport === 'http'}
                />
                <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  The SSE endpoint URL for the MCP server
                </p>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Headers (JSON object){' '}
                  {isEdit && <span className="text-gray-400">(leave blank to keep existing)</span>}
                </label>
                <textarea
                  value={data.headers}
                  onChange={(e) => setData('headers', e.target.value)}
                  placeholder='{"Authorization": "Bearer your-token"}'
                  rows={3}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm font-mono text-xs"
                />
                <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  HTTP headers to include in requests
                </p>
              </div>
            </>
          )}

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Connect Timeout (seconds)
            </label>
            <input
              type="number"
              min="1"
              max="300"
              value={data.connect_timeout}
              onChange={(e) => setData('connect_timeout', parseInt(e.target.value))}
              className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
            />
          </div>

          <div className="flex items-center">
            <input
              type="checkbox"
              id="enabled"
              checked={data.enabled}
              onChange={(e) => setData('enabled', e.target.checked)}
              className="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
            />
            <label
              htmlFor="enabled"
              className="ml-2 block text-sm text-gray-700 dark:text-gray-300"
            >
              Enabled
            </label>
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
