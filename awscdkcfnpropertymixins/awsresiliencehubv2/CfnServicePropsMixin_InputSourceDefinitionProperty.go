package awsresiliencehubv2


// An input source for the service.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const inputSourceDefinitionProperty: resiliencehubv2.CfnServicePropsMixin.InputSourceDefinitionProperty = {
//     resourceConfiguration: {
//       cfnStackArn: 'cfnStackArn',
//       designFileS3Url: 'designFileS3Url',
//       eks: {
//         clusterArn: 'clusterArn',
//         labelSelector: {
//           matchExpressions: [{
//             key: 'key',
//             operator: 'operator',
//             values: ['values'],
//           }],
//           matchLabels: {
//             matchLabelsKey: 'matchLabels',
//           },
//         },
//         namespaces: ['namespaces'],
//       },
//       resourceTags: [{
//         key: 'key',
//         values: ['values'],
//       }],
//       tfStateFileUrl: 'tfStateFileUrl',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-inputsourcedefinition.html
//
type CfnServicePropsMixin_InputSourceDefinitionProperty struct {
	// Resource configuration for an input source.
	//
	// Provide exactly one field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-inputsourcedefinition.html#cfn-resiliencehubv2-service-inputsourcedefinition-resourceconfiguration
	//
	ResourceConfiguration interface{} `field:"optional" json:"resourceConfiguration" yaml:"resourceConfiguration"`
}

