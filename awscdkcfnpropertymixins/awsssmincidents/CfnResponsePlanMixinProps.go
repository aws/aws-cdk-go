package awsssmincidents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnResponsePlanPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmincidents as ssmincidents } from '@aws-cdk/cfn-property-mixins';
//   const cfnResponsePlanMixinProps: ssmincidents.CfnResponsePlanMixinProps = {
//     actions: [{
//       ssmAutomation: {
//         documentName: 'documentName',
//         documentVersion: 'documentVersion',
//         dynamicParameters: [{
//           key: 'key',
//           value: {
//             variable: 'variable',
//           },
//         }],
//         parameters: [{
//           key: 'key',
//           values: ['values'],
//         }],
//         roleArn: 'roleArn',
//         targetAccount: 'targetAccount',
//       },
//     }],
//     chatChannel: {
//       chatbotSns: ['chatbotSns'],
//     },
//     displayName: 'displayName',
//     engagements: ['engagements'],
//     incidentTemplate: {
//       dedupeString: 'dedupeString',
//       impact: 123,
//       incidentTags: [{
//         key: 'key',
//         value: 'value',
//       }],
//       notificationTargets: [{
//         snsTopicArn: 'snsTopicArn',
//       }],
//       summary: 'summary',
//       title: 'title',
//     },
//     integrations: [{
//       pagerDutyConfiguration: {
//         name: 'name',
//         pagerDutyIncidentConfiguration: {
//           serviceId: 'serviceId',
//         },
//         secretId: 'secretId',
//       },
//     }],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html
//
type CfnResponsePlanMixinProps struct {
	// The actions that the response plan starts at the beginning of an incident.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The  chat channel used for collaboration during an incident.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-chatchannel
	//
	ChatChannel interface{} `field:"optional" json:"chatChannel" yaml:"chatChannel"`
	// The human readable name of the response plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The Amazon Resource Name (ARN) for the contacts and escalation plans that the response plan engages during an incident.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-engagements
	//
	Engagements *[]*string `field:"optional" json:"engagements" yaml:"engagements"`
	// Details used to create an incident when using this response plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-incidenttemplate
	//
	IncidentTemplate interface{} `field:"optional" json:"incidentTemplate" yaml:"incidentTemplate"`
	// Information about third-party services integrated into the response plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-integrations
	//
	Integrations interface{} `field:"optional" json:"integrations" yaml:"integrations"`
	// The name of the response plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// An array of key-value pairs to apply to this resource.
	//
	// For more information, see [Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html#cfn-ssmincidents-responseplan-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

