package awsscn


// The Amazon S3 options.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const s3OptionsProperty: scn.CfnDataIntegrationFlowPropsMixin.S3OptionsProperty = {
//     fileType: 'fileType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-s3options.html
//
type CfnDataIntegrationFlowPropsMixin_S3OptionsProperty struct {
	// The file type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-s3options.html#cfn-scn-dataintegrationflow-s3options-filetype
	//
	FileType *string `field:"optional" json:"fileType" yaml:"fileType"`
}

