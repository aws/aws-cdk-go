package awsses


// The action to add a header to a message.
//
// When executed, this action will add the given header to the message.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const addHeaderActionProperty: ses.CfnMailManagerRuleSetPropsMixin.AddHeaderActionProperty = {
//     headerName: 'headerName',
//     headerValue: 'headerValue',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-addheaderaction.html
//
type CfnMailManagerRuleSetPropsMixin_AddHeaderActionProperty struct {
	// The name of the header to add to an email.
	//
	// The header must be prefixed with "X-". Headers are added regardless of whether the header name pre-existed in the email.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-addheaderaction.html#cfn-ses-mailmanagerruleset-addheaderaction-headername
	//
	HeaderName *string `field:"optional" json:"headerName" yaml:"headerName"`
	// The value of the header to add to the email.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-addheaderaction.html#cfn-ses-mailmanagerruleset-addheaderaction-headervalue
	//
	HeaderValue *string `field:"optional" json:"headerValue" yaml:"headerValue"`
}

