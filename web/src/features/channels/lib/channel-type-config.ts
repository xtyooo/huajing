/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import {
  CHANNEL_TYPES,
  CHANNEL_TYPE_ANHE,
  CHANNEL_TYPE_ZHOU_SD,
  CHANNEL_TYPE_AUTODL_H3,
  CHANNEL_TYPE_DIAOMAO,
  CHANNEL_TYPE_SHAFU,
  CHANNEL_TYPE_MANJU,
  CHANNEL_TYPE_NAONAO,
  CHANNEL_TYPE_MANYING,
  CHANNEL_TYPE_WANCHEN,
  CHANNEL_TYPE_YAOCHEN,
  CHANNEL_TYPE_LONGXIA6,
  CHANNEL_TYPE_SNUMOM,
  CHANNEL_TYPE_XXUAN,
  CHANNEL_TYPE_XXUAN_UPSCALE,
  CHANNEL_TYPE_SEEDANCE,
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPE_SUB2_API,
} from '../constants'

// ============================================================================
// Channel Type Configuration
// ============================================================================

export interface ChannelTypeConfig {
  id: number
  name: string
  icon: string
  defaultBaseUrl?: string
  requiresOrganization?: boolean
  requiresRegion?: boolean
  supportedModels?: string[]
  hints?: {
    baseUrl?: string
    key?: string
    models?: string
    other?: string
  }
  validation?: {
    keyFormat?: RegExp
    keyMinLength?: number
  }
}

/**
 * Configuration for each channel type
 */
export const CHANNEL_TYPE_CONFIGS: Record<number, ChannelTypeConfig> = {
  1: {
    id: 1,
    name: CHANNEL_TYPES[1],
    icon: 'openai',
    defaultBaseUrl: 'https://api.openai.com',
    requiresOrganization: true,
    hints: {
      baseUrl: 'Default: https://api.openai.com',
      key: 'Format: sk-...',
      models: 'gpt-4,gpt-4-turbo,gpt-3.5-turbo',
    },
    validation: {
      keyFormat: /^sk-/,
      keyMinLength: 20,
    },
  },
  3: {
    id: 3,
    name: CHANNEL_TYPES[3],
    icon: 'azure',
    requiresRegion: true,
    hints: {
      baseUrl: 'Azure OpenAI Endpoint',
      key: 'Azure API Key',
      models: 'Deployment names',
    },
  },
  14: {
    id: 14,
    name: CHANNEL_TYPES[14],
    icon: 'anthropic',
    defaultBaseUrl: 'https://api.anthropic.com',
    hints: {
      key: 'Format: sk-ant-...',
      models: 'claude-3-opus,claude-3-sonnet,claude-3-haiku',
    },
  },
  24: {
    id: 24,
    name: CHANNEL_TYPES[24],
    icon: 'google',
    hints: {
      key: 'Google API Key',
      models: 'gemini-pro,gemini-pro-vision',
    },
  },
  41: {
    id: 41,
    name: CHANNEL_TYPES[41],
    icon: 'google',
    requiresRegion: true,
    hints: {
      key: 'Service account JSON or API key',
      models: 'gemini-pro,gemini-1.5-pro',
      other: 'Region config: {"default": "us-central1"}',
    },
  },
  43: {
    id: 43,
    name: CHANNEL_TYPES[43],
    icon: 'deepseek',
    defaultBaseUrl: 'https://api.deepseek.com',
    hints: {
      key: 'DeepSeek API Key',
      models: 'deepseek-chat,deepseek-coder',
    },
  },
  20: {
    id: 20,
    name: CHANNEL_TYPES[20],
    icon: 'openrouter',
    defaultBaseUrl: 'https://openrouter.ai/api',
    hints: {
      key: 'OpenRouter API Key',
      models: 'Use model IDs from OpenRouter',
    },
  },
  56: {
    id: 56,
    name: CHANNEL_TYPES[56],
    icon: 'replicate',
    defaultBaseUrl: 'https://api.replicate.com',
    hints: {
      key: 'Replicate API Token',
      models: 'Replicate model IDs',
      baseUrl: 'Default: https://api.replicate.com',
    },
  },
  64: {
    id: 64,
    name: CHANNEL_TYPES[64],
    icon: 'newapi',
    hints: {
      baseUrl: 'Fallback base URL',
      key: 'Used by route auth templates',
      models: 'Models exposed by this channel',
    },
  },
  65: {
    id: 65,
    name: CHANNEL_TYPES[65],
    icon: 'volcengine',
    defaultBaseUrl: 'https://api.pro666.top',
    hints: {
      baseUrl: 'Default: https://api.pro666.top',
      key: 'Bearer API key',
      models: 'doubao-seedance-2-0-fast-260128,doubao-seedance-2-0-260128',
      other:
        'Video task channel; result URL is passed through directly without local caching.',
    },
  },
  66: {
    id: 66,
    name: CHANNEL_TYPES[66],
    icon: 'openai',
    defaultBaseUrl: 'https://aivideo.beauty',
    hints: {
      baseUrl: 'Default: https://aivideo.beauty',
      key: 'Bearer API key',
      models: 'aivide-2.0 or sd0717',
      other:
        'Video task channel. Upstream uses POST /v2/generate and GET /v2/generate/{task_id}.',
    },
  },
  67: {
    id: 67,
    name: CHANNEL_TYPES[67],
    icon: 'volcengine',
    defaultBaseUrl: 'https://token-api.wufan.com',
    hints: {
      baseUrl: 'Default: https://token-api.wufan.com',
      key: 'Bearer API key',
      models: 'wufan,Seedance-2.0,Seedance-2.0-Mini',
      other:
        'Video task channel. Client calls /v1/videos; upstream uses Wufan Seedance generations API.',
    },
  },
  [CHANNEL_TYPE_ANHE]: {
    id: CHANNEL_TYPE_ANHE,
    name: CHANNEL_TYPES[CHANNEL_TYPE_ANHE],
    icon: 'volcengine',
    defaultBaseUrl: 'https://anhedean.cn',
    supportedModels: ['seedance-2-5-480p', 'seedance-2-5-720p'],
    hints: {
      baseUrl: 'Default: https://anhedean.cn',
      key: 'Bearer API key',
      models: 'seedance-2-5-480p,seedance-2-5-720p',
      other:
        'Video task channel. Client calls /v1/videos; upstream creation returns HTTP 202 Accepted.',
    },
  },
  [CHANNEL_TYPE_ZHOU_SD]: {
    id: CHANNEL_TYPE_ZHOU_SD,
    name: CHANNEL_TYPES[CHANNEL_TYPE_ZHOU_SD],
    icon: 'volcengine',
    defaultBaseUrl: 'https://bf.dszyym.com',
    supportedModels: ['sd2-720p', 'sd2-fast-720p'],
    hints: {
      baseUrl: 'Default: https://bf.dszyym.com',
      key: 'Bearer API key',
      models: 'sd2-720p,sd2-fast-720p',
      other:
        'Video task channel. Client calls /v1/videos; upstream uses duration and extra_images/extra_videos/extra_audios.',
    },
  },
  [CHANNEL_TYPE_AUTODL_H3]: {
    id: CHANNEL_TYPE_AUTODL_H3,
    name: CHANNEL_TYPES[CHANNEL_TYPE_AUTODL_H3],
    icon: 'volcengine',
    defaultBaseUrl: 'https://autodl.art',
    supportedModels: [
      'minimax_h3_lightx2v_no_pic',
      'minimax_h3_image_audio_to_video_v2_15s',
      'minimax_h3_b99_002',
    ],
    hints: {
      baseUrl: 'Default: https://autodl.art',
      key: 'Raw AutoDL ComfyUI token',
      models:
        'minimax_h3_lightx2v_no_pic,minimax_h3_image_audio_to_video_v2_15s,minimax_h3_b99_002',
      other:
        'Video task channel. Client calls /v1/videos; upstream runs AutoDL ComfyUI workflows and polling uses GET.',
    },
  },
  [CHANNEL_TYPE_DIAOMAO]: {
    id: CHANNEL_TYPE_DIAOMAO,
    name: CHANNEL_TYPES[CHANNEL_TYPE_DIAOMAO],
    icon: 'volcengine',
    defaultBaseUrl: 'https://llm.chre3.com',
    supportedModels: ['sd2-c8'],
    hints: {
      baseUrl: 'Default: https://llm.chre3.com',
      key: 'Bearer API key',
      models: 'sd2-c8',
      other:
        'OpenAI-compatible video channel with image, video, audio, and compliance reference support.',
    },
  },
  [CHANNEL_TYPE_SHAFU]: {
    id: CHANNEL_TYPE_SHAFU,
    name: CHANNEL_TYPES[CHANNEL_TYPE_SHAFU],
    icon: 'openai',
    defaultBaseUrl: 'https://shafu.it.com',
    supportedModels: ['sd-480p', 'sd-720p', 'sd-1080p', 'sdf-480p', 'sdf-720p'],
    hints: {
      baseUrl: 'Default: https://shafu.it.com',
      key: 'Bearer NewAPI token',
      models: 'sd-480p,sd-720p,sd-1080p,sdf-480p,sdf-720p',
      other:
        'NewAPI/Sora video channel with JSON and multipart reference media, face processing, polling, and authenticated content download.',
    },
  },
  [CHANNEL_TYPE_MANJU]: {
    id: CHANNEL_TYPE_MANJU,
    name: CHANNEL_TYPES[CHANNEL_TYPE_MANJU],
    icon: 'aliyun',
    defaultBaseUrl: 'https://api.manjuai.top',
    supportedModels: [
      'wan3.0-t2v',
      'wan3.0-i2v',
      'wan3.0-r2v',
      'wan3.0-prime-t2v',
      'wan3.0-prime-i2v',
      'wan3.0-prime-r2v',
    ],
    hints: {
      baseUrl: 'Default: https://api.manjuai.top',
      key: 'Bearer API key',
      models:
        'wan3.0-t2v,wan3.0-i2v,wan3.0-r2v,wan3.0-prime-t2v,wan3.0-prime-i2v,wan3.0-prime-r2v',
      other:
        'Wan 3.0 video channel with explicit text, first-frame image, and multi-reference model modes.',
    },
  },
  [CHANNEL_TYPE_NAONAO]: {
    id: CHANNEL_TYPE_NAONAO,
    name: CHANNEL_TYPES[CHANNEL_TYPE_NAONAO],
    icon: 'openai',
    defaultBaseUrl: 'https://gpt.qinnaonao.com',
    supportedModels: [
      'wan3.0-video',
      'seedance-2.0',
      'seedance-2.0-fast',
      'seedance-2.5',
    ],
    hints: {
      baseUrl: 'Default: https://gpt.qinnaonao.com',
      key: 'Bearer NewAPI token for the video group',
      models: 'wan3.0-video,seedance-2.0,seedance-2.0-fast,seedance-2.5',
      other:
        'Video-only channel. Fixed 720p; supports text, image, and audio references. Upstream content endpoint is not supported.',
    },
  },
  [CHANNEL_TYPE_MANYING]: {
    id: CHANNEL_TYPE_MANYING,
    name: CHANNEL_TYPES[CHANNEL_TYPE_MANYING],
    icon: 'openai',
    defaultBaseUrl: 'https://shafu.it.com',
    supportedModels: ['sd-480p', 'sd-720p', 'sd-1080p', 'sdf-480p', 'sdf-720p'],
    hints: {
      baseUrl: 'Default: https://shafu.it.com',
      key: 'Bearer NewAPI token',
      models: 'sd-480p,sd-720p,sd-1080p,sdf-480p,sdf-720p',
      other:
        'Video-only SD/SDF channel with fixed model resolution, multimodal references, frame mode, and authenticated content download.',
    },
  },
  [CHANNEL_TYPE_WANCHEN]: {
    id: CHANNEL_TYPE_WANCHEN,
    name: CHANNEL_TYPES[CHANNEL_TYPE_WANCHEN],
    icon: 'openai',
    defaultBaseUrl: 'https://api.qilingze.com',
    supportedModels: ['SD2.5-满血-HN-720P'],
  },
  [CHANNEL_TYPE_YAOCHEN]: {
    id: CHANNEL_TYPE_YAOCHEN,
    name: CHANNEL_TYPES[CHANNEL_TYPE_YAOCHEN],
    icon: 'openai',
    defaultBaseUrl: 'https://api.chengyuapi.top',
    // Model IDs are account-specific; fetch the video catalog using the key.
    supportedModels: [],
    hints: {
      models: 'Models fetched from upstream /v1/models',
    },
  },
  [CHANNEL_TYPE_LONGXIA6]: {
    id: CHANNEL_TYPE_LONGXIA6,
    name: CHANNEL_TYPES[CHANNEL_TYPE_LONGXIA6],
    icon: 'openai',
    defaultBaseUrl: 'https://api8.longxiaai.store',
    supportedModels: [
      'LongXia-video-seedance2_0-mini-express',
      'LongXia-video-seedance2_0-fast-express',
      'LongXia-video-seedance2_0-standard-express',
      'LongXia-video-seedance2_0-standard-express-PerSecond',
      'LongXia-video-seedance2_5-standard-480p-express',
      'LongXia-video-seedance2_5-standard-480p-express-PerSecond',
      'LongXia-video-seedance2_5-standard-720p-express',
      'LongXia-video-seedance2_5-standard-720p-express-PerSecond',
      'LongXia-video-seedance2_5-standard-720p-reference-video-express',
      'LongXia-video-minimax-h3-express',
      'LongXia-video-gemini-omni-flash-express',
    ],
    hints: {
      models: 'Models fetched from upstream /v1/models',
    },
  },
  [CHANNEL_TYPE_XXUAN]: {
    id: CHANNEL_TYPE_XXUAN,
    name: CHANNEL_TYPES[CHANNEL_TYPE_XXUAN],
    icon: 'openai',
    defaultBaseUrl: 'https://api.xxuanaigc.cn/open/v1',
    supportedModels: [],
    hints: {
      models:
        'Fetch product IDs from upstream /catalog; configure public model mappings and prices separately.',
    },
  },
  [CHANNEL_TYPE_XXUAN_UPSCALE]: {
    id: CHANNEL_TYPE_XXUAN_UPSCALE,
    name: CHANNEL_TYPES[CHANNEL_TYPE_XXUAN_UPSCALE],
    icon: 'openai',
    defaultBaseUrl: 'https://api.xxuanaigc.cn/open/v1',
    supportedModels: ['xxuan-video-upscale'],
    hints: {
      models:
        'Use a public model alias for routing and pricing. Source video is uploaded automatically; duration is verified upstream.',
    },
  },
  [CHANNEL_TYPE_SNUMOM]: {
    id: CHANNEL_TYPE_SNUMOM,
    name: CHANNEL_TYPES[CHANNEL_TYPE_SNUMOM],
    icon: 'openai',
    defaultBaseUrl: 'https://snumom.com',
    supportedModels: [
      'sd-2.5',
      'seedance2.5-1',
      'seedance2.5-2',
      'seedance2-5',
      'seedance-2.0-mini',
      'seedance-933',
      'seedance2.0-933-V',
      'seedance2.5',
      'dreamina-seedance-2-0',
      'dreamina-seedance-2-0-fast',
      'dreamina-seedance-2-0-mini',
      'dreamina-seedance-2-5',
      'grok-imagine-video-1.5',
      'grok-imagine-video-1.5-fast',
      'grok-imagine-video-1.5-lite',
      'rh-minimaxh3-overseas',
      'rh-minimaxh3-pro-overseas',
      'wan3.0-video',
      'wan3.0-video-prime',
      'wan3.0-image',
      'wan3.0-image-prime',
    ],
    hints: { models: 'Models fetched from upstream /v1/models' },
  },
  [CHANNEL_TYPE_SEEDANCE]: {
    id: CHANNEL_TYPE_SEEDANCE,
    name: CHANNEL_TYPES[CHANNEL_TYPE_SEEDANCE],
    icon: 'openai',
    defaultBaseUrl: '',
    supportedModels: [
      'seedance2.0-P',
      'seedance2.5-P',
      'seedance2.0-mini-P',
      'seedance2.0-fast-P',
      'seedance2.5-flash-P',
    ],
    hints: {
      baseUrl:
        'Platform BASE_URL from your console (with or without /v1; it is added automatically).',
      key: 'Bearer API key created in the platform console',
      models:
        'Recommended public names only; map any model configured by the platform. Capabilities and prices are validated upstream.',
      other:
        'Standard /v1/videos channel: references/content passthrough, first/last frame modes, authenticated content fallback, cache 99% to 100%.',
    },
  },
  [CHANNEL_TYPE_SUB2_API]: {
    id: CHANNEL_TYPE_SUB2_API,
    name: CHANNEL_TYPES[CHANNEL_TYPE_SUB2_API],
    icon: 'Sub2API',
    hints: {
      baseUrl: 'Sub2API gateway base URL',
      key: 'Sub2API API Key',
      models: 'Models fetched from upstream /v1/models',
    },
  },
  [CHANNEL_TYPE_NEW_API]: {
    id: CHANNEL_TYPE_NEW_API,
    name: CHANNEL_TYPES[CHANNEL_TYPE_NEW_API],
    icon: 'NewAPI',
    hints: {
      baseUrl: 'Base URL is required for this channel type',
      key: 'Enter API key for this channel',
      models: 'Models',
    },
  },
}

/**
 * Get configuration for a channel type
 */
export function getChannelTypeConfig(type: number): ChannelTypeConfig {
  return (
    CHANNEL_TYPE_CONFIGS[type] || {
      id: type,
      name: CHANNEL_TYPES[type as keyof typeof CHANNEL_TYPES] || 'Unknown',
      icon: 'openai',
    }
  )
}

/**
 * Check if channel type requires organization field
 */
export function requiresOrganization(type: number): boolean {
  return CHANNEL_TYPE_CONFIGS[type]?.requiresOrganization || false
}

/**
 * Check if channel type requires region configuration
 */
export function requiresRegion(type: number): boolean {
  return CHANNEL_TYPE_CONFIGS[type]?.requiresRegion || false
}

/**
 * Get default base URL for channel type
 */
export function getDefaultBaseUrl(type: number): string {
  return CHANNEL_TYPE_CONFIGS[type]?.defaultBaseUrl || ''
}

/**
 * Get hints for channel type
 */
export function getChannelTypeHints(type: number) {
  return CHANNEL_TYPE_CONFIGS[type]?.hints || {}
}

/**
 * Validate API key format for channel type
 */
export function validateKeyFormat(type: number, key: string): boolean {
  const config = CHANNEL_TYPE_CONFIGS[type]
  if (!config?.validation) return true

  const { keyFormat, keyMinLength } = config.validation

  if (keyMinLength && key.length < keyMinLength) {
    return false
  }

  if (keyFormat && !keyFormat.test(key)) {
    return false
  }

  return true
}
