package scanner

import "testing"

func TestAmazonTranscribe(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"python", map[string]string{
			"requirements.txt": "boto3\n",
			"transcribe.py": `import boto3


def transcribe_file(job_name, file_uri, transcribe_client):
    transcribe_client.start_transcription_job(
        TranscriptionJobName=job_name,
        Media={"MediaFileUri": file_uri},
        MediaFormat="wav",
        LanguageCode="en-US",
    )


def main():
    transcribe_client = boto3.client("transcribe")
    file_uri = "s3://test-transcribe/answer2.wav"
    transcribe_file("Example-job", file_uri, transcribe_client)


if __name__ == "__main__":
    main()
`,
		}, TierCalled},
		{"node", map[string]string{
			"package.json": `{"dependencies":{"@aws-sdk/client-transcribe":"^3.1199.0"}}`,
			"a.js": `import { TranscribeClient, StartTranscriptionJobCommand } from "@aws-sdk/client-transcribe";
const client = new TranscribeClient({ region: "us-east-1" });
await client.send(new StartTranscriptionJobCommand({ TranscriptionJobName: "j", Media: { MediaFileUri: "s3://b/a.wav" } }));
`,
		}, TierCalled},
		{"node streaming", map[string]string{
			"package.json": `{"dependencies":{"@aws-sdk/client-transcribe-streaming":"^3.1199.0"}}`,
			"a.js": `import { TranscribeStreamingClient, StartStreamTranscriptionCommand } from "@aws-sdk/client-transcribe-streaming";
const client = new TranscribeStreamingClient({ region: "us-east-1" });
const r = await client.send(new StartStreamTranscriptionCommand({ LanguageCode: "en-US", MediaEncoding: "pcm", MediaSampleRateHertz: 44100, AudioStream: audio() }));
`,
		}, TierCalled},
		{"other AWS client", map[string]string{
			"a.py": `import boto3
client = boto3.client("s3")
`,
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"transcribe": tc.want})
		})
	}
}
