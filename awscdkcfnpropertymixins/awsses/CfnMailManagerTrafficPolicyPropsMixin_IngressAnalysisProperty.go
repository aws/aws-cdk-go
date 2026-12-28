package awsses


// The Add On ARN and its returned value that is evaluated in a policy statement's conditional expression to either deny or block the incoming email.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ingressAnalysisProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.IngressAnalysisProperty = {
//     analyzer: 'analyzer',
//     resultField: 'resultField',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressanalysis.html
//
type CfnMailManagerTrafficPolicyPropsMixin_IngressAnalysisProperty struct {
	// The Amazon Resource Name (ARN) of an Add On.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressanalysis.html#cfn-ses-mailmanagertrafficpolicy-ingressanalysis-analyzer
	//
	Analyzer *string `field:"optional" json:"analyzer" yaml:"analyzer"`
	// The returned value from an Add On.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressanalysis.html#cfn-ses-mailmanagertrafficpolicy-ingressanalysis-resultfield
	//
	ResultField *string `field:"optional" json:"resultField" yaml:"resultField"`
}

