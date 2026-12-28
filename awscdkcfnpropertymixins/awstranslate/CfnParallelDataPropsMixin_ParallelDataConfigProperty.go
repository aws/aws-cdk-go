package awstranslate


// Specifies the format and S3 location of the parallel data input file.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_translate as translate } from '@aws-cdk/cfn-property-mixins';
//   const parallelDataConfigProperty: translate.CfnParallelDataPropsMixin.ParallelDataConfigProperty = {
//     format: 'format',
//     s3Uri: 's3Uri',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-paralleldata-paralleldataconfig.html
//
type CfnParallelDataPropsMixin_ParallelDataConfigProperty struct {
	// The format of the parallel data input file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-paralleldata-paralleldataconfig.html#cfn-translate-paralleldata-paralleldataconfig-format
	//
	Format *string `field:"optional" json:"format" yaml:"format"`
	// The URI of the Amazon S3 folder that contains the parallel data input file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-paralleldata-paralleldataconfig.html#cfn-translate-paralleldata-paralleldataconfig-s3uri
	//
	S3Uri *string `field:"optional" json:"s3Uri" yaml:"s3Uri"`
}

