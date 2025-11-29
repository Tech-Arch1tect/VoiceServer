import React from 'react';
import { Head, Link, router } from '@inertiajs/react';
import Layout from '../../components/Layout';
import FlashMessages from '../../components/FlashMessages';

interface Device {
  id: number;
  name: string;
  host: string;
  port: string;
  enabled: boolean;
  created_at: string;
  stt_provider_type: string;
  stt_config_name: string;
  tts_provider_type: string;
  tts_config_name: string;
  llm_provider_type: string;
  llm_config_name: string;
  vad_provider_type: string;
  vad_config_name: string;
}

interface Props {
  title: string;
  devices: Device[];
  csrfToken?: string;
}

export default function AdminDevices({ title, devices, csrfToken }: Props) {
  const handleDelete = (id: number, name: string) => {
    if (confirm(`Are you sure you want to delete "${name}"?`)) {
      router.post(
        `/admin/devices/${id}/delete`,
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
          <div className="flex-1 min-w-0">
            <h2 className="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:text-3xl sm:truncate">
              {title}
            </h2>
          </div>
          <div className="mt-4 flex md:mt-0 md:ml-4">
            <Link
              href="/admin/devices/create"
              className="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
            >
              Add Device
            </Link>
          </div>
        </div>

        <FlashMessages />

        <div className="mt-8 flex flex-col">
          <div className="-my-2 -mx-4 overflow-x-auto sm:-mx-6 lg:-mx-8">
            <div className="inline-block min-w-full py-2 align-middle md:px-6 lg:px-8">
              <div className="overflow-hidden shadow ring-1 ring-black dark:ring-white ring-opacity-5 dark:ring-opacity-10 md:rounded-lg">
                <table className="min-w-full divide-y divide-gray-300 dark:divide-gray-600">
                  <thead className="bg-gray-50 dark:bg-gray-800">
                    <tr>
                      <th
                        scope="col"
                        className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider"
                      >
                        Device
                      </th>
                      <th
                        scope="col"
                        className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider"
                      >
                        Providers
                      </th>
                      <th
                        scope="col"
                        className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider"
                      >
                        Status
                      </th>
                      <th scope="col" className="relative px-6 py-3">
                        <span className="sr-only">Actions</span>
                      </th>
                    </tr>
                  </thead>
                  <tbody className="bg-white dark:bg-gray-900 divide-y divide-gray-200 dark:divide-gray-700">
                    {devices.map((device) => (
                      <tr key={device.id}>
                        <td className="px-6 py-4 whitespace-nowrap">
                          <div className="text-sm font-medium text-gray-900 dark:text-white">
                            {device.name}
                          </div>
                          <div className="text-sm text-gray-500 dark:text-gray-400">
                            {device.host}:{device.port}
                          </div>
                        </td>
                        <td className="px-6 py-4">
                          <div className="text-xs space-y-1">
                            {device.stt_config_name && (
                              <div className="text-gray-500 dark:text-gray-400">
                                STT:{' '}
                                <span className="text-gray-700 dark:text-gray-300">
                                  {device.stt_config_name}
                                </span>
                              </div>
                            )}
                            {device.tts_config_name && (
                              <div className="text-gray-500 dark:text-gray-400">
                                TTS:{' '}
                                <span className="text-gray-700 dark:text-gray-300">
                                  {device.tts_config_name}
                                </span>
                              </div>
                            )}
                            {device.llm_config_name && (
                              <div className="text-gray-500 dark:text-gray-400">
                                LLM:{' '}
                                <span className="text-gray-700 dark:text-gray-300">
                                  {device.llm_config_name}
                                </span>
                              </div>
                            )}
                            {device.vad_config_name && (
                              <div className="text-gray-500 dark:text-gray-400">
                                VAD:{' '}
                                <span className="text-gray-700 dark:text-gray-300">
                                  {device.vad_config_name}
                                </span>
                              </div>
                            )}
                          </div>
                        </td>
                        <td className="px-6 py-4 whitespace-nowrap">
                          <span
                            className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                              device.enabled
                                ? 'bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200'
                                : 'bg-gray-100 dark:bg-gray-700 text-gray-800 dark:text-gray-300'
                            }`}
                          >
                            {device.enabled ? 'Enabled' : 'Disabled'}
                          </span>
                        </td>
                        <td className="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                          <Link
                            href={`/admin/devices/${device.id}/edit`}
                            className="text-indigo-600 dark:text-indigo-400 hover:text-indigo-900 dark:hover:text-indigo-300"
                          >
                            Edit
                          </Link>
                          <button
                            onClick={() => handleDelete(device.id, device.name)}
                            className="text-red-600 dark:text-red-400 hover:text-red-900 dark:hover:text-red-300"
                          >
                            Delete
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>

                {devices.length === 0 && (
                  <div className="text-center py-12">
                    <div className="text-sm text-gray-500 dark:text-gray-400">
                      No devices configured yet.
                    </div>
                    <Link
                      href="/admin/devices/create"
                      className="mt-2 inline-flex items-center text-sm text-indigo-600 dark:text-indigo-400 hover:text-indigo-900"
                    >
                      Add your first device
                    </Link>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      </div>
    </Layout>
  );
}
