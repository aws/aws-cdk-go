package awsssm


// A GCP project with its ID and optional display name.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   const gcpProjectProperty: ssm.CfnCloudConnectorPropsMixin.GcpProjectProperty = {
//     projectDisplayName: 'projectDisplayName',
//     projectId: 'projectId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-gcpproject.html
//
type CfnCloudConnectorPropsMixin_GcpProjectProperty struct {
	// The display name of the GCP project.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-gcpproject.html#cfn-ssm-cloudconnector-gcpproject-projectdisplayname
	//
	ProjectDisplayName *string `field:"optional" json:"projectDisplayName" yaml:"projectDisplayName"`
	// The GCP project ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-gcpproject.html#cfn-ssm-cloudconnector-gcpproject-projectid
	//
	ProjectId *string `field:"optional" json:"projectId" yaml:"projectId"`
}

