package awsses


// Sends the email to the internet using the ses:SendRawEmail API.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const sendActionProperty: ses.CfnMailManagerRuleSetPropsMixin.SendActionProperty = {
//     actionFailurePolicy: 'actionFailurePolicy',
//     roleArn: 'roleArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-sendaction.html
//
type CfnMailManagerRuleSetPropsMixin_SendActionProperty struct {
	// A policy that states what to do in the case of failure.
	//
	// The action will fail if there are configuration errors. For example, the caller does not have the permissions to call the sendRawEmail API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-sendaction.html#cfn-ses-mailmanagerruleset-sendaction-actionfailurepolicy
	//
	ActionFailurePolicy *string `field:"optional" json:"actionFailurePolicy" yaml:"actionFailurePolicy"`
	// The Amazon Resource Name (ARN) of the role to use for this action.
	//
	// This role must have access to the ses:SendRawEmail API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-sendaction.html#cfn-ses-mailmanagerruleset-sendaction-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
}

