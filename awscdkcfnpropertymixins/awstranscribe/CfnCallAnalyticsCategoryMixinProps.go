package awstranscribe

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnCallAnalyticsCategoryPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transcribe as transcribe } from '@aws-cdk/cfn-property-mixins';
//   const cfnCallAnalyticsCategoryMixinProps: transcribe.CfnCallAnalyticsCategoryMixinProps = {
//     categoryName: 'categoryName',
//     inputType: 'inputType',
//     rules: [{
//       interruptionFilter: {
//         absoluteTimeRange: {
//           endTime: 123,
//           first: 123,
//           last: 123,
//           startTime: 123,
//         },
//         negate: false,
//         participantRole: 'participantRole',
//         relativeTimeRange: {
//           endPercentage: 123,
//           first: 123,
//           last: 123,
//           startPercentage: 123,
//         },
//         threshold: 123,
//       },
//       nonTalkTimeFilter: {
//         absoluteTimeRange: {
//           endTime: 123,
//           first: 123,
//           last: 123,
//           startTime: 123,
//         },
//         negate: false,
//         relativeTimeRange: {
//           endPercentage: 123,
//           first: 123,
//           last: 123,
//           startPercentage: 123,
//         },
//         threshold: 123,
//       },
//       sentimentFilter: {
//         absoluteTimeRange: {
//           endTime: 123,
//           first: 123,
//           last: 123,
//           startTime: 123,
//         },
//         negate: false,
//         participantRole: 'participantRole',
//         relativeTimeRange: {
//           endPercentage: 123,
//           first: 123,
//           last: 123,
//           startPercentage: 123,
//         },
//         sentiments: ['sentiments'],
//       },
//       transcriptFilter: {
//         absoluteTimeRange: {
//           endTime: 123,
//           first: 123,
//           last: 123,
//           startTime: 123,
//         },
//         negate: false,
//         participantRole: 'participantRole',
//         relativeTimeRange: {
//           endPercentage: 123,
//           first: 123,
//           last: 123,
//           startPercentage: 123,
//         },
//         targets: ['targets'],
//         transcriptFilterType: 'transcriptFilterType',
//       },
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transcribe-callanalyticscategory.html
//
type CfnCallAnalyticsCategoryMixinProps struct {
	// A unique name, chosen by you, for your Call Analytics category.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transcribe-callanalyticscategory.html#cfn-transcribe-callanalyticscategory-categoryname
	//
	CategoryName *string `field:"optional" json:"categoryName" yaml:"categoryName"`
	// The input type associated with the specified category.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transcribe-callanalyticscategory.html#cfn-transcribe-callanalyticscategory-inputtype
	//
	InputType *string `field:"optional" json:"inputType" yaml:"inputType"`
	// Rules define a Call Analytics category.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transcribe-callanalyticscategory.html#cfn-transcribe-callanalyticscategory-rules
	//
	Rules interface{} `field:"optional" json:"rules" yaml:"rules"`
	// Tags associated with the Call Analytics category.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transcribe-callanalyticscategory.html#cfn-transcribe-callanalyticscategory-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

