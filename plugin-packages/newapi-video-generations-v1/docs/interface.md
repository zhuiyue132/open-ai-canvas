# NewAPI Video Generations Channel 2 接口字段

## 协议身份

- 插件 ID：`newapi-video-generations-v1`。
- Provider ID：`newapi-channel-2`。
- 能力：`video`。
- 默认 Base URL：`http://127.0.0.1:3000`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/video/generations`。
- 查询：`GET /v1/video/generations/{{taskId}}`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 视频模型 ID。 |
| `prompt` | string | 是 | `prompt` | 视频提示词。 |
| `images` | media[] | 否 | `metadata.content[].image_url` | 显式 role 图片输入，默认 role 为 `reference_image`。 |
| `videos` | media[] | 否 | `metadata.content[].video_url` | 参考视频，默认 role 为 `reference_video`。 |
| `audios` | media[] | 否 | `metadata.content[].audio_url` | 参考音频或音色，默认 role 为 `reference_audio`。 |
| `duration` | integer | 否 | `seconds` | 时长秒数。 |
| `aspectRatio` | string | 否 | `metadata.ratio` | 画幅比例，缺省 `16:9`。 |
| `resolution` | string | 否 | `metadata.resolution` | 分辨率档位。 |
| `generateAudio` | boolean | 否 | `metadata.generate_audio` | 是否生成音频。 |
| `watermark` | boolean | 否 | `metadata.watermark` | 水印开关。该端点目前未下发，留待厂商适配器开放。 |
| `omni_reference_task_type` | string | 否 | `providerOptions.newapi-channel-2.omni_reference_task_type` | Seedance 2.5 任务类型：auto/reference/edit/extend。edit 时本地将 `metadata.ratio` 固定为 `adaptive`、`metadata.duration` 固定为 `-1`，顶层 `seconds` 置 `0`；extend 时只固定画幅 `adaptive`。NewAPI 中转会丢弃本字段，仅用于宿主侧参数适配。 |
| `providerOptions` | object | 否 | `provider-specific fields` | 插件命名空间内的厂商扩展字段。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/video/generations"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.prompt` | `{"$ref":"request.prompt"}` |
| `create.body.seconds` | `{"$if":{"condition":{"$eq":[{"$ref":"request.providerOptions.newapi-channel-2.omni_reference_task_type"},"edit"]},"then":"0","else":{"$toString":{"$ref":"request.duration"}}}}` |
| `create.body.metadata.content` | `{"$omitEmpty":{"$concatArrays":[image_url,video_url,audio_url]}}` |
| `create.body.metadata.ratio` | `{"$if":{"condition":{"$or":[{"$eq":[{"$ref":"request.providerOptions.newapi-channel-2.omni_reference_task_type"},"edit"]},{"$eq":[{"$ref":"request.providerOptions.newapi-channel-2.omni_reference_task_type"},"extend"]}]},"then":"adaptive","else":{"$coalesce":[{"$ref":"request.aspectRatio"},"16:9"]}}}` |
| `create.body.metadata.duration` | `{"$if":{"condition":{"$eq":[{"$ref":"request.providerOptions.newapi-channel-2.omni_reference_task_type"},"edit"]},"then":-1,"else":null}}` |
| `create.body.metadata.resolution` | `{"$omitEmpty":{"$ref":"request.resolution"}}` |
| `create.body.metadata.generate_audio` | `{"$ref":"request.generateAudio"}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/video/generations/{{taskId}}"` |

## Provider 扩展键

- `providerOptions.newapi-channel-2.omni_reference_task_type`

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.data.task_id"},{"$ref":"response.data.taskId"},{"$ref":"response.task_id"},{"$ref":"response.taskId"},{"$ref":"response.data.id"},{"$ref":"response.id"},{"$ref":"taskId"}]}` |
| `response.status` | `{"$coalesce":[{"$ref":"response.status"},{"$ref":"response.state"},{"$ref":"response.data.status"},"pending"]}` |
| `response.message` | `{"$coalesce":[{"$ref":"response.error.message"},{"$ref":"response.message"},{"$ref":"response.fail_reason"},{"$ref":"response.data.fail_reason"},{"$ref":"response.data.error.message"}]}` |
| `response.videos` | `{"$coalesce":[{"$map":{"from":{"$ref":"response.data"},"as":"item","in":{"$coalesce":[{"$ref":"item.url"},{"$ref":"item.video_url"},{"$ref":"item.videoUrl"},{"$ref":"item.output_url"},{"$ref":"item.outputUrl"}]}}},{"$ref":"response.data.result_url"},{"$ref":"response.data.video_url"},{"$ref":"response.data.output_url"},{"$ref":"response.data.url"},{"$ref":"response.data.metadata.url"},{"$ref":"response.data.data.video_url"},{"$ref":"response.data.data.output_url"},{"$ref":"response.data.data.result_url"},{"$ref":"response.data.data.url"},{"$ref":"response.data.data.metadata.url"},{"$ref":"response.video_url"},{"$ref":"response.videoUrl"},{"$ref":"response.result_url"},{"$ref":"response.output_url"},{"$ref":"response.url"},{"$ref":"response.metadata.url"},{"$ref":"response.output.url"}]}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.resultEphemeral` | `true` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

该包只代表上述线协议 profile；同一品牌的其他 endpoint、云区域或网关包装必须使用独立插件，不能根据模型名猜测。

### 为什么参考素材只能走 metadata

`POST /v1/video/generations` 的解码结构是固定的 `TaskSubmitReq`，只有
`prompt / model / mode / image / images / size / duration / seconds / input_reference / metadata`
这几个 JSON 字段。Go 的 `encoding/json` 默认丢弃未知字段且不报错，所以写成
`image_urls` / `video_urls` / `aspect_ratio` / `resolution` / `generate_audio`
会得到 `200` 和一条任务，但参考素材与画幅全部丢失，最终产出的是纯文生视频。

厂商适配器随后把 `metadata` 反序列化进自己的请求体（豆包 task 适配器为此暴露了
`content / ratio / resolution / generate_audio / watermark`）。因此本插件把媒体和生成参数
一律放在 `metadata` 内，顶层只留 `model`、`prompt`、`seconds`。

改这个模板前先核对该端点的解码结构；`TaskSubmitReq` 增加字段后才可以把对应参数移回顶层。

### Seedance 2.5 视频编辑任务（NewAPI 中转）

NewAPI 的 Doubao 适配器会丢弃 `omni_reference_task_type`，但会把 `metadata.ratio` 和 `metadata.duration` 透传给方舟。因此本插件在 `providerOptions.newapi-channel-2.omni_reference_task_type=edit` 时，于本地把顶层 `seconds` 置 0（避免 NewAPI 用 `seconds > 0` 覆盖 duration）、`metadata.ratio` 固定为 `adaptive`、`metadata.duration` 固定为 `-1`；`extend` 时只把画幅固定为 `adaptive`。上游仍按提示词自动识别 Seedance 视频编辑任务；`auto` 与 `reference` 保持用户选择的画幅和时长。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "newapi-video-generations-v1",
  "name": "NewAPI Video Generations Channel 2",
  "version": "2.0.3",
  "author": "NewAPI / 意绘",
  "description": "NewAPI Video Generations Channel 2 独立请求协议插件。",
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "newapi-channel-2",
        "label": "NewAPI Video Generations Channel 2",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "http://127.0.0.1:3000",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "metadata-content",
          "token": "参考图{n}"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "视频模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt/content/input",
            "description": "视频提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "first/last/reference image",
            "description": "显式 role 图片输入。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "reference video",
            "description": "参考视频。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "reference audio/voice",
            "description": "参考音频或音色。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration/seconds",
            "description": "时长秒数。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio/aspect_ratio/size",
            "description": "画幅比例或尺寸。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "分辨率档位。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "required": false,
            "mapping": "generate_audio",
            "description": "是否生成音频。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "required": false,
            "mapping": "watermark",
            "description": "水印开关。"
          },
          {
            "name": "omni_reference_task_type",
            "type": "string",
            "required": false,
            "mapping": "providerOptions.newapi-channel-2.omni_reference_task_type",
            "description": "Seedance 2.5 任务类型：auto/reference/edit/extend。edit 时本地将 metadata.ratio 固定为 adaptive、metadata.duration 固定为 -1，顶层 seconds 置 0；extend 时仅固定画幅 adaptive。NewAPI 中转会丢弃本字段，仅用于宿主侧参数适配。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "插件命名空间内的厂商扩展字段。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/video/generations",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "seconds": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "request.providerOptions.newapi-channel-2.omni_reference_task_type"
                    },
                    "edit"
                  ]
                },
                "then": "0",
                "else": {
                  "$toString": {
                    "$ref": "request.duration"
                  }
                }
              }
            },
            "metadata": {
              "content": {
                "$omitEmpty": {
                  "$concatArrays": [
                    {
                      "$map": {
                        "from": {
                          "$sortByOrder": {
                            "$ref": "request.images"
                          }
                        },
                        "as": "media",
                        "in": {
                          "type": "image_url",
                          "image_url": {
                            "url": {
                              "$ref": "media.value"
                            }
                          },
                          "role": {
                            "$coalesce": [
                              {
                                "$ref": "media.role"
                              },
                              "reference_image"
                            ]
                          }
                        }
                      }
                    },
                    {
                      "$map": {
                        "from": {
                          "$sortByOrder": {
                            "$ref": "request.videos"
                          }
                        },
                        "as": "media",
                        "in": {
                          "type": "video_url",
                          "video_url": {
                            "url": {
                              "$ref": "media.value"
                            }
                          },
                          "role": {
                            "$coalesce": [
                              {
                                "$ref": "media.role"
                              },
                              "reference_video"
                            ]
                          }
                        }
                      }
                    },
                    {
                      "$map": {
                        "from": {
                          "$sortByOrder": {
                            "$ref": "request.audios"
                          }
                        },
                        "as": "media",
                        "in": {
                          "type": "audio_url",
                          "audio_url": {
                            "url": {
                              "$ref": "media.value"
                            }
                          },
                          "role": {
                            "$coalesce": [
                              {
                                "$ref": "media.role"
                              },
                              "reference_audio"
                            ]
                          }
                        }
                      }
                    }
                  ]
                }
              },
              "ratio": {
                "$if": {
                  "condition": {
                    "$or": [
                      {
                        "$eq": [
                          {
                            "$ref": "request.providerOptions.newapi-channel-2.omni_reference_task_type"
                          },
                          "edit"
                        ]
                      },
                      {
                        "$eq": [
                          {
                            "$ref": "request.providerOptions.newapi-channel-2.omni_reference_task_type"
                          },
                          "extend"
                        ]
                      }
                    ]
                  },
                  "then": "adaptive",
                  "else": {
                    "$coalesce": [
                      {
                        "$ref": "request.aspectRatio"
                      },
                      "16:9"
                    ]
                  }
                }
              },
              "duration": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$ref": "request.providerOptions.newapi-channel-2.omni_reference_task_type"
                      },
                      "edit"
                    ]
                  },
                  "then": -1,
                  "else": null
                }
              },
              "resolution": {
                "$omitEmpty": {
                  "$ref": "request.resolution"
                }
              },
              "generate_audio": {
                "$ref": "request.generateAudio"
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/video/generations/{{taskId}}"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.data.task_id"
              },
              {
                "$ref": "response.data.taskId"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.taskId"
              },
              {
                "$ref": "response.data.id"
              },
              {
                "$ref": "response.id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.status"
              },
              {
                "$ref": "response.state"
              },
              {
                "$ref": "response.data.status"
              },
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.message"
              },
              {
                "$ref": "response.fail_reason"
              },
              {
                "$ref": "response.data.fail_reason"
              },
              {
                "$ref": "response.data.error.message"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$map": {
                  "from": {
                    "$ref": "response.data"
                  },
                  "as": "item",
                  "in": {
                    "$coalesce": [
                      {
                        "$ref": "item.url"
                      },
                      {
                        "$ref": "item.video_url"
                      },
                      {
                        "$ref": "item.videoUrl"
                      },
                      {
                        "$ref": "item.output_url"
                      },
                      {
                        "$ref": "item.outputUrl"
                      }
                    ]
                  }
                }
              },
              {
                "$ref": "response.data.result_url"
              },
              {
                "$ref": "response.data.video_url"
              },
              {
                "$ref": "response.data.output_url"
              },
              {
                "$ref": "response.data.url"
              },
              {
                "$ref": "response.data.metadata.url"
              },
              {
                "$ref": "response.data.data.video_url"
              },
              {
                "$ref": "response.data.data.output_url"
              },
              {
                "$ref": "response.data.data.result_url"
              },
              {
                "$ref": "response.data.data.url"
              },
              {
                "$ref": "response.data.data.metadata.url"
              },
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.videoUrl"
              },
              {
                "$ref": "response.result_url"
              },
              {
                "$ref": "response.output_url"
              },
              {
                "$ref": "response.url"
              },
              {
                "$ref": "response.metadata.url"
              },
              {
                "$ref": "response.output.url"
              }
            ]
          },
          "errorPaths": [
            "error.code"
          ],
          "resultEphemeral": true
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
