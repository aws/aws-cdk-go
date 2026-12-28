package previewawstranscribeevents


// Type definition for ResponseElements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as transcribe_events } from '@aws-cdk/mixins-preview/aws-transcribe';
//   const responseElements: transcribe_events.AWSAPICallViaCloudTrail.ResponseElements = {
//     languageCode: ['languageCode'],
//     transcriptionJob: {
//       creationTime: ['creationTime'],
//       languageCode: ['languageCode'],
//       media: {
//         mediaFileUri: ['mediaFileUri'],
//       },
//       mediaFormat: ['mediaFormat'],
//       mediaSampleRateHertz: ['mediaSampleRateHertz'],
//       settings: {
//         channelIdentification: ['channelIdentification'],
//         vocabularyName: ['vocabularyName'],
//       },
//       transcriptionJobName: ['transcriptionJobName'],
//       transcriptionJobStatus: ['transcriptionJobStatus'],
//     },
//     vocabularyName: ['vocabularyName'],
//     vocabularyState: ['vocabularyState'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElements struct {
	// languageCode property.
	//
	// Specify an array of string values to match this event if the actual value of languageCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LanguageCode *[]*string `field:"optional" json:"languageCode" yaml:"languageCode"`
	// transcriptionJob property.
	//
	// Specify an array of string values to match this event if the actual value of transcriptionJob is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TranscriptionJob *AWSAPICallViaCloudTrail_TranscriptionJob `field:"optional" json:"transcriptionJob" yaml:"transcriptionJob"`
	// vocabularyName property.
	//
	// Specify an array of string values to match this event if the actual value of vocabularyName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VocabularyName *[]*string `field:"optional" json:"vocabularyName" yaml:"vocabularyName"`
	// vocabularyState property.
	//
	// Specify an array of string values to match this event if the actual value of vocabularyState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VocabularyState *[]*string `field:"optional" json:"vocabularyState" yaml:"vocabularyState"`
}

