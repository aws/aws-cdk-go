package awsssm


// The targets for the cloud connector.
//
// If omitted, the entire organization is targeted.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   const gcpConfigurationTargetsProperty: ssm.CfnCloudConnectorPropsMixin.GcpConfigurationTargetsProperty = {
//     projects: [{
//       projectDisplayName: 'projectDisplayName',
//       projectId: 'projectId',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-gcpconfigurationtargets.html
//
type CfnCloudConnectorPropsMixin_GcpConfigurationTargetsProperty struct {
	// List of GCP projects.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-gcpconfigurationtargets.html#cfn-ssm-cloudconnector-gcpconfigurationtargets-projects
	//
	Projects interface{} `field:"optional" json:"projects" yaml:"projects"`
}

