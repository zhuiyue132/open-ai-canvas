import { preserveVideoSettings } from "@/lib/media-settings";
import { VideoSettingsPanel, videoResolutionLabel, videoSecondsLabel, videoSizeLabel, videoTaskTypeLabel } from "@/components/video-settings-panel";
import { canvasThemes } from "@/lib/canvas-theme";
import { modelCapabilityConfigFor, videoProfileForOperation } from "@/lib/model-capabilities";
import { useActiveTheme } from "@/stores/canvas/use-canvas-theme-store";
import { resolveModelRequestConfig, type AiConfig } from "@/stores/use-config-store";
import type { CanvasVideoTaskType } from "@/types/canvas";
import { useTranslation } from "react-i18next";
import { CanvasSettingsPopover, type CanvasSettingsPlacement } from "./canvas-settings-popover";

type VideoPopoverProps = {
    config: AiConfig;
    operation?: string;
    onConfigChange: (key: keyof AiConfig, value: string) => void;
    videoTaskType?: CanvasVideoTaskType;
    onVideoTaskTypeChange?: (value: CanvasVideoTaskType) => void;
    buttonClassName?: string;
    placement?: CanvasSettingsPlacement;
    getPopupContainer?: (triggerNode: HTMLElement) => HTMLElement;
    autoAdjustOverflow?: boolean;
};

export function CanvasVideoSettingsPopover({ config, operation, onConfigChange, videoTaskType, onVideoTaskTypeChange, ...popover }: VideoPopoverProps) {
    const { t } = useTranslation();
    const theme = canvasThemes[useActiveTheme()];
    const modelProfile = modelCapabilityConfigFor(config, config.model).video;
    const profile = modelProfile && operation ? videoProfileForOperation(modelProfile, operation) : modelProfile;
    const selected = profile ? preserveVideoSettings(profile, { seconds: config.videoSeconds, ratio: config.size, resolution: config.vquality }, resolveModelRequestConfig(config, config.model).interfaceType) : undefined;
    const parts: string[] = [];
    if (profile?.resolutions.length && selected) parts.push(videoResolutionLabel(selected.resolution));
    if (profile?.ratios.length && selected) parts.push(videoSizeLabel(selected.ratio));
    parts.push(videoSecondsLabel(selected?.seconds || config.videoSeconds));
    const taskType = videoTaskType && videoTaskType !== "auto" ? videoTaskType : undefined;
    if (taskType) parts.push(videoTaskTypeLabel(taskType));
    return (
        <CanvasSettingsPopover {...popover} label={t("canvasC.videoSettings.label")} summary={parts.join(" · ")}>
            <VideoSettingsPanel config={config} operation={operation} onConfigChange={onConfigChange} theme={theme} className="space-y-3" videoTaskType={videoTaskType} onVideoTaskTypeChange={onVideoTaskTypeChange} />
        </CanvasSettingsPopover>
    );
}
