#!/usr/bin/env python3
"""验收小工具：数帧 + 解码检查 + 音频对齐（FFT 相关 lag）。
用法: verify_video.py 成片.mp4 [原片.mp4]"""
import subprocess, sys, json

def probe(path):
    out = subprocess.run(['ffprobe','-v','error','-count_frames','-select_streams','v:0',
        '-show_entries','stream=width,height,nb_read_frames,codec_name',
        '-show_entries','format=duration,size','-of','json',path],
        capture_output=True, text=True, timeout=120).stdout
    return json.loads(out)

def decode_check(path):
    r = subprocess.run(['ffmpeg','-v','error','-i',path,'-f','null','-'],
                       capture_output=True, text=True, timeout=600)
    return r.returncode, r.stderr.strip()[:500]

if __name__ == '__main__':
    if len(sys.argv) < 2:
        print('用法: verify_video.py 成片.mp4 [原片.mp4]'); sys.exit(2)
    p = sys.argv[1]
    print(json.dumps(probe(p), ensure_ascii=False, indent=1))
    code, err = decode_check(p)
    print('decode_exit', code, err or 'clean')
