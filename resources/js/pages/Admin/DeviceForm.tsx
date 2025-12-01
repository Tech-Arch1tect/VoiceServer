import React, { useState } from 'react';
import { Head, router } from '@inertiajs/react';
import Layout from '../../components/Layout';
import FlashMessages from '../../components/FlashMessages';

interface ProviderOption {
  id: number;
  name: string;
  type: string;
}

interface MCPServerOption {
  id: number;
  name: string;
  transport: string;
  enabled: boolean;
}

interface Device {
  id: number;
  name: string;
  host: string;
  port: string;
  enabled: boolean;
  stt_provider_type: string;
  stt_config_id: number | null;
  tts_provider_type: string;
  tts_config_id: number | null;
  llm_provider_type: string;
  llm_config_id: number | null;
  vad_provider_type: string;
  vad_config_id: number | null;
}

interface Props {
  title: string;
  device: Device | null;
  sttConfigs: ProviderOption[];
  ttsConfigs: ProviderOption[];
  llmConfigs: ProviderOption[];
  vadConfigs: ProviderOption[];
  mcpServers: MCPServerOption[];
  selectedMcpIds: number[];
  csrfToken?: string;
}

export default function DeviceForm({
  title,
  device,
  sttConfigs,
  ttsConfigs,
  llmConfigs,
  vadConfigs,
  mcpServers,
  selectedMcpIds,
  csrfToken,
}: Props) {
  const isEdit = device !== null;

  const [formData, setFormData] = useState({
    name: device?.name || '',
    host: device?.host || '',
    port: device?.port || '6053',
    encryption_key: '',
    enabled: device?.enabled ?? true,
    stt_provider_type:
      device?.stt_provider_type || (sttConfigs.length > 0 ? sttConfigs[0].type : ''),
    stt_config_id: device?.stt_config_id || (sttConfigs.length > 0 ? sttConfigs[0].id : null),
    tts_provider_type:
      device?.tts_provider_type || (ttsConfigs.length > 0 ? ttsConfigs[0].type : ''),
    tts_config_id: device?.tts_config_id || (ttsConfigs.length > 0 ? ttsConfigs[0].id : null),
    llm_provider_type:
      device?.llm_provider_type || (llmConfigs.length > 0 ? llmConfigs[0].type : ''),
    llm_config_id: device?.llm_config_id || (llmConfigs.length > 0 ? llmConfigs[0].id : null),
    vad_provider_type:
      device?.vad_provider_type || (vadConfigs.length > 0 ? vadConfigs[0].type : ''),
    vad_config_id: device?.vad_config_id || (vadConfigs.length > 0 ? vadConfigs[0].id : null),
    mcp_server_ids: selectedMcpIds || [],
  });

  const [processing, setProcessing] = useState(false);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setProcessing(true);

    const url = isEdit ? `/admin/devices/${device.id}` : '/admin/devices';

    router.post(url, formData, {
      headers: { 'X-CSRF-Token': csrfToken || '' },
      onFinish: () => setProcessing(false),
    });
  };

  const handleConfigSelect = (
    category: 'stt' | 'tts' | 'llm' | 'vad',
    option: ProviderOption | null
  ) => {
    if (option) {
      setFormData({
        ...formData,
        [`${category}_provider_type`]: option.type,
        [`${category}_config_id`]: option.id,
      });
    } else {
      setFormData({
        ...formData,
        [`${category}_provider_type`]: '',
        [`${category}_config_id`]: null,
      });
    }
  };

  const handleMcpToggle = (serverId: number) => {
    const current = formData.mcp_server_ids;
    const updated = current.includes(serverId)
      ? current.filter((id) => id !== serverId)
      : [...current, serverId];
    setFormData({ ...formData, mcp_server_ids: updated });
  };

  return (
    <Layout>
      <Head title={title} />

      <div className="max-w-3xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="md:flex md:items-center md:justify-between mb-6">
          <h2 className="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:text-3xl sm:truncate">
            {title}
          </h2>
        </div>

        <FlashMessages />

        <form
          onSubmit={handleSubmit}
          className="space-y-6 bg-white dark:bg-gray-800 shadow rounded-lg p-6"
        >
          <div className="grid grid-cols-1 gap-6 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Device Name
              </label>
              <input
                type="text"
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                required
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                placeholder="Living Room Voice Assistant"
              />
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Host
              </label>
              <input
                type="text"
                value={formData.host}
                onChange={(e) => setFormData({ ...formData, host: e.target.value })}
                required
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                placeholder="home-assistant-voice.local"
              />
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Port
              </label>
              <input
                type="text"
                value={formData.port}
                onChange={(e) => setFormData({ ...formData, port: e.target.value })}
                className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                placeholder="6053"
              />
            </div>

            {!isEdit && (
              <div className="sm:col-span-2">
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Encryption Key
                </label>
                <input
                  type="password"
                  value={formData.encryption_key}
                  onChange={(e) => setFormData({ ...formData, encryption_key: e.target.value })}
                  required={!isEdit}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                  placeholder="Base64-encoded encryption key from ESPHome"
                />
                <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  Find this in your ESPHome device configuration
                </p>
              </div>
            )}

            <div className="sm:col-span-2">
              <div className="flex items-center">
                <input
                  type="checkbox"
                  checked={formData.enabled}
                  onChange={(e) => setFormData({ ...formData, enabled: e.target.checked })}
                  className="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
                />
                <label className="ml-2 block text-sm text-gray-700 dark:text-gray-300">
                  Device Enabled
                </label>
              </div>
            </div>
          </div>

          <div className="border-t border-gray-200 dark:border-gray-700 pt-6">
            <h3 className="text-lg font-medium text-gray-900 dark:text-white mb-4">
              Provider Configuration
            </h3>

            <div className="grid grid-cols-1 gap-6 sm:grid-cols-2">
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Speech-to-Text (STT)
                </label>
                <select
                  value={formData.stt_config_id || ''}
                  onChange={(e) => {
                    const option = sttConfigs.find((c) => c.id === Number(e.target.value));
                    handleConfigSelect('stt', option || null);
                  }}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                >
                  <option value="">No STT provider</option>
                  {sttConfigs.map((config) => (
                    <option key={config.id} value={config.id}>
                      {config.name} ({config.type})
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Text-to-Speech (TTS)
                </label>
                <select
                  value={formData.tts_config_id || ''}
                  onChange={(e) => {
                    const option = ttsConfigs.find((c) => c.id === Number(e.target.value));
                    handleConfigSelect('tts', option || null);
                  }}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                >
                  <option value="">No TTS provider</option>
                  {ttsConfigs.map((config) => (
                    <option key={config.id} value={config.id}>
                      {config.name} ({config.type})
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Language Model (LLM)
                </label>
                <select
                  value={formData.llm_config_id || ''}
                  onChange={(e) => {
                    const option = llmConfigs.find((c) => c.id === Number(e.target.value));
                    handleConfigSelect('llm', option || null);
                  }}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                >
                  <option value="">No LLM provider</option>
                  {llmConfigs.map((config) => (
                    <option key={config.id} value={config.id}>
                      {config.name} ({config.type})
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300">
                  Voice Activity Detection (VAD)
                </label>
                <select
                  value={formData.vad_config_id || ''}
                  onChange={(e) => {
                    const option = vadConfigs.find((c) => c.id === Number(e.target.value));
                    handleConfigSelect('vad', option || null);
                  }}
                  className="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
                >
                  <option value="">No VAD provider</option>
                  {vadConfigs.map((config) => (
                    <option key={config.id} value={config.id}>
                      {config.name} ({config.type})
                    </option>
                  ))}
                </select>
              </div>
            </div>

            {sttConfigs.length === 0 &&
              ttsConfigs.length === 0 &&
              llmConfigs.length === 0 &&
              vadConfigs.length === 0 && (
                <p className="mt-4 text-sm text-yellow-600 dark:text-yellow-400">
                  No provider configurations found. You'll need to create provider configs before
                  the device can function.
                </p>
              )}
          </div>

          <div className="border-t border-gray-200 dark:border-gray-700 pt-6">
            <h3 className="text-lg font-medium text-gray-900 dark:text-white mb-4">MCP Servers</h3>
            <p className="text-sm text-gray-500 dark:text-gray-400 mb-4">
              Select which MCP (Model Context Protocol) servers this device should use for external
              tool access.
            </p>

            {mcpServers.length > 0 ? (
              <div className="space-y-3">
                {mcpServers.map((server) => (
                  <div
                    key={server.id}
                    className={`flex items-center justify-between p-3 rounded-lg border ${
                      formData.mcp_server_ids.includes(server.id)
                        ? 'border-indigo-500 bg-indigo-50 dark:bg-indigo-900/20'
                        : 'border-gray-200 dark:border-gray-700'
                    }`}
                  >
                    <div className="flex items-center">
                      <input
                        type="checkbox"
                        id={`mcp-${server.id}`}
                        checked={formData.mcp_server_ids.includes(server.id)}
                        onChange={() => handleMcpToggle(server.id)}
                        disabled={!server.enabled}
                        className="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
                      />
                      <label
                        htmlFor={`mcp-${server.id}`}
                        className={`ml-3 block text-sm font-medium ${
                          server.enabled
                            ? 'text-gray-700 dark:text-gray-300'
                            : 'text-gray-400 dark:text-gray-500'
                        }`}
                      >
                        {server.name}
                      </label>
                    </div>
                    <div className="flex items-center space-x-2">
                      <span
                        className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-medium ${
                          server.transport === 'stdio'
                            ? 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200'
                            : 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                        }`}
                      >
                        {server.transport.toUpperCase()}
                      </span>
                      {!server.enabled && (
                        <span className="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-400">
                          Disabled
                        </span>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-sm text-gray-500 dark:text-gray-400">
                No MCP servers configured.{' '}
                <a
                  href="/admin/mcp-servers/create"
                  className="text-indigo-600 dark:text-indigo-400 hover:underline"
                >
                  Create one
                </a>{' '}
                to enable external tool access.
              </p>
            )}
          </div>

          <div className="flex justify-end space-x-3 pt-4">
            <button
              type="button"
              onClick={() => router.get('/admin/devices')}
              className="px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={processing}
              className="px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
            >
              {processing ? 'Saving...' : isEdit ? 'Update Device' : 'Create Device'}
            </button>
          </div>
        </form>
      </div>
    </Layout>
  );
}
