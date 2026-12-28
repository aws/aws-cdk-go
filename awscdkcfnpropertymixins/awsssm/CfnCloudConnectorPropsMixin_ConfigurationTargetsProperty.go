package awsssm


// The targets for the cloud connector.
//
// If omitted, the entire tenant is targeted.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   const configurationTargetsProperty: ssm.CfnCloudConnectorPropsMixin.ConfigurationTargetsProperty = {
//     subscriptions: [{
//       displayName: 'displayName',
//       id: 'id',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-configurationtargets.html
//
type CfnCloudConnectorPropsMixin_ConfigurationTargetsProperty struct {
	// List of Azure subscriptions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-configurationtargets.html#cfn-ssm-cloudconnector-configurationtargets-subscriptions
	//
	Subscriptions interface{} `field:"optional" json:"subscriptions" yaml:"subscriptions"`
}

