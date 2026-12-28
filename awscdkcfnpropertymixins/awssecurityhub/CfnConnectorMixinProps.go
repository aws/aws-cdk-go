package awssecurityhub


// Properties for CfnConnectorPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const cfnConnectorMixinProps: securityhub.CfnConnectorMixinProps = {
//     description: 'description',
//     name: 'name',
//     provider: {
//       azure: {
//         awsConfigConnectorArn: 'awsConfigConnectorArn',
//         azureRegions: ['azureRegions'],
//         scopeConfiguration: {
//           scopeType: 'scopeType',
//           scopeValues: ['scopeValues'],
//         },
//       },
//       gcp: {
//         awsConfigConnectorArn: 'awsConfigConnectorArn',
//         gcpRegions: ['gcpRegions'],
//         scopeConfiguration: {
//           scopeType: 'scopeType',
//           scopeValues: ['scopeValues'],
//         },
//       },
//     },
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connector.html
//
type CfnConnectorMixinProps struct {
	// The description of the connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connector.html#cfn-securityhub-connector-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connector.html#cfn-securityhub-connector-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The CSPM provider configuration for the connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connector.html#cfn-securityhub-connector-provider
	//
	Provider interface{} `field:"optional" json:"provider" yaml:"provider"`
	// A key-value pair to associate with a resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connector.html#cfn-securityhub-connector-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

