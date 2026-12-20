package protocol

import (
	"context"
	"strings"
	"testing"
)

func TestVideoReferencesWithTopLevelPrompt(t *testing.T) {
	rule := VideoReferenceContract{Layout: "input-media-top-prompt", Token: "@参考图{n}"}
	request := GenerationRequest{Prompt: "参考图1起身", Images: []MediaReference{{ID: "actor", URL: "actor.png", Role: "reference_image"}}}
	input := map[string]any{"prompt": "独立的嵌套字段", "media": []any{
		map[string]any{"type": "reference_audio", "url": "voice.mp3"},
		map[string]any{"type": "reference_image", "url": "actor.png"},
	}}
	body := map[string]any{"prompt": request.Prompt, "input": input}
	bound, err := rule.Bind(request, &RequestSpec{Body: body})
	if err != nil || bound.Tokens["actor"] != "@参考图1" {
		t.Fatalf("reference binding=%v err=%v", bound.Tokens, err)
	}
	bound.Set("@参考图1起身")
	if body["prompt"] != "@参考图1起身" || input["prompt"] != "独立的嵌套字段" {
		t.Fatalf("wrong prompt slot: %v", body)
	}
}

func TestVideoReferencesWithMetadataImages(t *testing.T) {
	rule := VideoReferenceContract{Layout: "metadata-reference-images", Token: "参考图{n}"}
	request := GenerationRequest{Prompt: "角色走入场景", Images: []MediaReference{
		{ID: "actor", URL: "actor.png", Order: 1}, {ID: "scene", URL: "scene.png", Order: 2},
	}}
	metadata := map[string]any{"referenceImages": []any{"scene.png", "actor.png"}}
	body := map[string]any{"prompt": request.Prompt, "metadata": metadata}
	bound, err := rule.Bind(request, &RequestSpec{Body: body})
	if err != nil || bound.Tokens["scene"] != "参考图1" || bound.Tokens["actor"] != "参考图2" {
		t.Fatalf("reference binding=%v err=%v", bound.Tokens, err)
	}
	bound.Set("参考图2走入参考图1")
	if body["prompt"] != "参考图2走入参考图1" || metadata["prompt"] != nil {
		t.Fatalf("wrong prompt slot: %v", body)
	}
}

func TestNewAPIVideoGenerationsCarriesMediaInMetadata(t *testing.T) {
	adapter := officialPackageAdapter(t, "newapi-video-generations-v1.yingce-plugin", "newapi-channel-2")
	request := GenerationRequest{
		Model: "doubao-seedance-2-0-mini-260615", Prompt: "按 @视频1 重拍，主体用 @图片1", Operation: "reference_to_video",
		Duration: 14, AspectRatio: "9:16", Resolution: "720p",
		Images: []MediaReference{{ID: "subject", Role: "reference_image", URL: "subject.png", Order: 1}},
		Videos: []MediaReference{{ID: "source", Role: "reference_video", URL: "source.mp4", Order: 1}},
	}
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	// 该端点只解码 model/prompt/seconds/size/images/duration/metadata：写在外层的媒体与生成参数
	// 会被 Go 的 JSON 解码静默丢弃，并产出一条与参考素材无关的纯文生视频。
	for _, field := range []string{"image_urls", "video_urls", "audio_urls", "aspect_ratio", "resolution", "generate_audio"} {
		if body[field] != nil {
			t.Errorf("%s 不在该端点的解码结构内，必须放进 metadata", field)
		}
	}
	if body["seconds"] != "14" || body["model"] != request.Model {
		t.Errorf("顶层字段 = %v", body)
	}
	metadata, _ := body["metadata"].(map[string]any)
	if metadata["ratio"] != "9:16" || metadata["resolution"] != "720p" || metadata["generate_audio"] != false {
		t.Errorf("metadata 生成参数 = %v", metadata)
	}
	content, _ := metadata["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("metadata.content = %v", content)
	}
	image, _ := content[0].(map[string]any)
	video, _ := content[1].(map[string]any)
	if image["type"] != "image_url" || image["role"] != "reference_image" || image["image_url"].(map[string]any)["url"] != "subject.png" {
		t.Errorf("图片素材块 = %v", image)
	}
	if video["type"] != "video_url" || video["role"] != "reference_video" || video["video_url"].(map[string]any)["url"] != "source.mp4" {
		t.Errorf("视频素材块 = %v", video)
	}
	prompt, err := adapter.Metadata().VideoReferences.Bind(request, &spec)
	if err != nil || prompt.Tokens["subject"] != "参考图1" {
		t.Fatalf("reference binding=%v err=%v", prompt.Tokens, err)
	}
	prompt.Set("按 参考图1 重拍")
	if spec.Body.(map[string]any)["prompt"] != "按 参考图1 重拍" {
		t.Fatalf("提示词槽位写错：%v", spec.Body)
	}
}

func TestNewAPIVideoGenerationsSeedanceTaskType(t *testing.T) {
	adapter := officialPackageAdapter(t, "newapi-video-generations-v1.yingce-plugin", "newapi-channel-2")
	cases := []struct {
		name         string
		taskType     string
		wantSeconds  string
		wantRatio    string
		wantDuration any
	}{
		{name: "auto", taskType: "auto", wantSeconds: "21", wantRatio: "16:9", wantDuration: nil},
		{name: "edit", taskType: "edit", wantSeconds: "0", wantRatio: "adaptive", wantDuration: float64(-1)},
		{name: "extend", taskType: "extend", wantSeconds: "21", wantRatio: "adaptive", wantDuration: nil},
		{name: "reference", taskType: "reference", wantSeconds: "21", wantRatio: "16:9", wantDuration: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := GenerationRequest{
				Model: "doubao-seedance-2-5-260628", Prompt: "原样输出参考视频", Duration: 21, AspectRatio: "16:9", Resolution: "720p",
				Videos:          []MediaReference{{URL: "source.mp4", Role: "reference_video"}},
				ProviderOptions: map[string]map[string]any{"newapi-channel-2": {"omni_reference_task_type": tc.taskType}},
			}
			spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if err != nil {
				t.Fatal(err)
			}
			body := manifestTestBody(t, spec)
			if body["seconds"] != tc.wantSeconds {
				t.Fatalf("seconds = %#v, want %q", body["seconds"], tc.wantSeconds)
			}
			metadata, _ := body["metadata"].(map[string]any)
			if metadata["ratio"] != tc.wantRatio {
				t.Fatalf("metadata.ratio = %#v, want %q", metadata["ratio"], tc.wantRatio)
			}
			gotDuration, hasDuration := metadata["duration"]
			if tc.wantDuration == nil {
				if hasDuration {
					t.Fatalf("metadata.duration = %#v, want omitted", gotDuration)
				}
				return
			}
			if !hasDuration || gotDuration != tc.wantDuration {
				t.Fatalf("metadata.duration = %#v (present=%v), want %#v", gotDuration, hasDuration, tc.wantDuration)
			}
		})
	}
}

func TestIndexedVideoReferenceSlots(t *testing.T) {
	rule := VideoReferenceContract{Layout: "indexed-images", Token: "@图片{n}"}
	request := GenerationRequest{Prompt: "参考图1和参考图2", Images: []MediaReference{{ID: "one", URL: "one.png"}, {ID: "two", URL: "two.png"}}}
	body := map[string]any{"prompt": request.Prompt, "ref_image_1": "one.png", "ref_image_0": "two.png", "ref_audio_0": "audio.mp3", "first_frame": "frame.png"}
	spec := RequestSpec{Body: body}
	prompt, err := rule.Bind(request, &spec)
	if err != nil || prompt.Tokens["two"] != "@图片1" || prompt.Tokens["one"] != "@图片2" {
		t.Fatalf("wire order = %v, %v", prompt.Tokens, err)
	}
	delete(body, "ref_image_0")
	if _, err := rule.Bind(request, &spec); err == nil || !strings.Contains(err.Error(), "ref_image_0") {
		t.Fatalf("gap in indexed keys was accepted: %v", err)
	}
}

func TestOpenAIVideoReferenceModes(t *testing.T) {
	adapter := officialPackageAdapter(t, "openai-videos.yingce-plugin", "newapi")
	images := []MediaReference{{ID: "image-b", URL: "same.png", Order: 2}, {ID: "image-a", URL: "same.png", Order: 1}}
	for _, entry := range []struct {
		operation string
		count     int
		field     string
		invalid   bool
	}{
		{"text_to_video", 0, "", false}, {"text_to_video", 1, "", true},
		{"", 1, "input_reference", false}, {"image_to_video", 1, "input_reference", false},
		{"", 2, "", true}, {"image_to_video", 2, "", true},
		{"reference_to_video", 1, "input_reference", false}, {"reference_to_video", 2, "input_reference[]", false},
	} {
		request := GenerationRequest{Model: "video", Prompt: "prompt", Operation: entry.operation, Images: images[:entry.count]}
		spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
		if (err != nil) != entry.invalid {
			t.Fatalf("operation %q count %d: %v", entry.operation, entry.count, err)
		}
		if entry.invalid {
			continue
		}
		if len(spec.Files) != entry.count {
			t.Fatalf("expected %d multipart parts, got %d", entry.count, len(spec.Files))
		}
		for index, part := range spec.Files {
			wantID := images[entry.count-1-index].ID
			if part.Name != entry.field || part.Reference.ID != wantID {
				t.Errorf("part %d = %s, %s; want %s, %s", index, part.Name, part.Reference.ID, entry.field, wantID)
			}
		}
	}
}

func TestAutoDLU30UsesOrderedImageAndAudioSlots(t *testing.T) {
	adapter := officialPackageAdapter(t, "autodl-comfyui.yingce-plugin", "autodl-comfyui")
	request := GenerationRequest{
		Model: "minimax_h3_zm_u30", Prompt: "参考图1", Operation: "image_to_video",
		Images: []MediaReference{{ID: "subject", Role: "reference_image", URL: "subject.png", Order: 2}, {ID: "frame", Role: "first_frame", URL: "frame.png", Order: 1}},
		Audios: []MediaReference{{URL: "voice.mp3"}},
	}
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := spec.Body.(map[string]any)
	if body["ref_image_0"] != "frame.png" || body["ref_image_1"] != "subject.png" || body["ref_audio_0"] != "voice.mp3" {
		t.Fatalf("U30 image/audio fields: %v", body)
	}
	prompt, err := adapter.Metadata().VideoReferences.Bind(request, &spec)
	if err != nil || prompt.Tokens["subject"] != "@图片2" {
		t.Fatalf("subject should occupy slot 2: %v, %v", prompt.Tokens, err)
	}
}
