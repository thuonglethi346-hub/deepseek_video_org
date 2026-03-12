<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.deepseek-video.org';

    public static function getInfo(): array
    {
        return [
            'name' => 'deepseek_video_org',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'DeepSeek Video official website backlink helper package.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
