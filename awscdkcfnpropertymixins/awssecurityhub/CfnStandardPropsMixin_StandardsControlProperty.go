package awssecurityhub


// Provides details about an individual security control.
//
// For a list of Security Hub CSPM controls, see [Security Hub CSPM controls reference](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-controls-reference.html) in the *AWS Security Hub CSPM User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const standardsControlProperty: securityhub.CfnStandardPropsMixin.StandardsControlProperty = {
//     reason: 'reason',
//     standardsControlArn: 'standardsControlArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-standard-standardscontrol.html
//
type CfnStandardPropsMixin_StandardsControlProperty struct {
	// A user-defined reason for changing a control's enablement status in a specified standard.
	//
	// If you are disabling a control, then this property is required.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-standard-standardscontrol.html#cfn-securityhub-standard-standardscontrol-reason
	//
	Reason *string `field:"optional" json:"reason" yaml:"reason"`
	// The Amazon Resource Name (ARN) of the control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-standard-standardscontrol.html#cfn-securityhub-standard-standardscontrol-standardscontrolarn
	//
	StandardsControlArn *string `field:"optional" json:"standardsControlArn" yaml:"standardsControlArn"`
}

