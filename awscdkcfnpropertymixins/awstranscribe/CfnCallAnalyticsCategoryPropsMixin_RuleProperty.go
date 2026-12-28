package awstranscribe


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transcribe as transcribe } from '@aws-cdk/cfn-property-mixins';
//   const ruleProperty: transcribe.CfnCallAnalyticsCategoryPropsMixin.RuleProperty = {
//     interruptionFilter: {
//       absoluteTimeRange: {
//         endTime: 123,
//         first: 123,
//         last: 123,
//         startTime: 123,
//       },
//       negate: false,
//       participantRole: 'participantRole',
//       relativeTimeRange: {
//         endPercentage: 123,
//         first: 123,
//         last: 123,
//         startPercentage: 123,
//       },
//       threshold: 123,
//     },
//     nonTalkTimeFilter: {
//       absoluteTimeRange: {
//         endTime: 123,
//         first: 123,
//         last: 123,
//         startTime: 123,
//       },
//       negate: false,
//       relativeTimeRange: {
//         endPercentage: 123,
//         first: 123,
//         last: 123,
//         startPercentage: 123,
//       },
//       threshold: 123,
//     },
//     sentimentFilter: {
//       absoluteTimeRange: {
//         endTime: 123,
//         first: 123,
//         last: 123,
//         startTime: 123,
//       },
//       negate: false,
//       participantRole: 'participantRole',
//       relativeTimeRange: {
//         endPercentage: 123,
//         first: 123,
//         last: 123,
//         startPercentage: 123,
//       },
//       sentiments: ['sentiments'],
//     },
//     transcriptFilter: {
//       absoluteTimeRange: {
//         endTime: 123,
//         first: 123,
//         last: 123,
//         startTime: 123,
//       },
//       negate: false,
//       participantRole: 'participantRole',
//       relativeTimeRange: {
//         endPercentage: 123,
//         first: 123,
//         last: 123,
//         startPercentage: 123,
//       },
//       targets: ['targets'],
//       transcriptFilterType: 'transcriptFilterType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-rule.html
//
type CfnCallAnalyticsCategoryPropsMixin_RuleProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-rule.html#cfn-transcribe-callanalyticscategory-rule-interruptionfilter
	//
	InterruptionFilter interface{} `field:"optional" json:"interruptionFilter" yaml:"interruptionFilter"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-rule.html#cfn-transcribe-callanalyticscategory-rule-nontalktimefilter
	//
	NonTalkTimeFilter interface{} `field:"optional" json:"nonTalkTimeFilter" yaml:"nonTalkTimeFilter"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-rule.html#cfn-transcribe-callanalyticscategory-rule-sentimentfilter
	//
	SentimentFilter interface{} `field:"optional" json:"sentimentFilter" yaml:"sentimentFilter"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transcribe-callanalyticscategory-rule.html#cfn-transcribe-callanalyticscategory-rule-transcriptfilter
	//
	TranscriptFilter interface{} `field:"optional" json:"transcriptFilter" yaml:"transcriptFilter"`
}

