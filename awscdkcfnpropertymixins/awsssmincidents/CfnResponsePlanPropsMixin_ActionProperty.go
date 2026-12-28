package awsssmincidents


// The `Action` property type specifies the configuration to launch.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmincidents as ssmincidents } from '@aws-cdk/cfn-property-mixins';
//   const actionProperty: ssmincidents.CfnResponsePlanPropsMixin.ActionProperty = {
//     ssmAutomation: {
//       documentName: 'documentName',
//       documentVersion: 'documentVersion',
//       dynamicParameters: [{
//         key: 'key',
//         value: {
//           variable: 'variable',
//         },
//       }],
//       parameters: [{
//         key: 'key',
//         values: ['values'],
//       }],
//       roleArn: 'roleArn',
//       targetAccount: 'targetAccount',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmincidents-responseplan-action.html
//
type CfnResponsePlanPropsMixin_ActionProperty struct {
	// Details about the Systems Manager automation document that will be used as a runbook during an incident.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmincidents-responseplan-action.html#cfn-ssmincidents-responseplan-action-ssmautomation
	//
	SsmAutomation interface{} `field:"optional" json:"ssmAutomation" yaml:"ssmAutomation"`
}

