package awsmsk


// Schema evolution configuration of the destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const schemaEvolutionProperty: msk.CfnChannelPropsMixin.SchemaEvolutionProperty = {
//     enableSchemaEvolution: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-schemaevolution.html
//
type CfnChannelPropsMixin_SchemaEvolutionProperty struct {
	// Whether schema evolution is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-schemaevolution.html#cfn-msk-channel-schemaevolution-enableschemaevolution
	//
	// Default: - false.
	//
	EnableSchemaEvolution interface{} `field:"optional" json:"enableSchemaEvolution" yaml:"enableSchemaEvolution"`
}

