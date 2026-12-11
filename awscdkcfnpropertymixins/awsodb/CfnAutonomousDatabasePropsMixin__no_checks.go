//go:build no_runtime_type_checking

package awsodb

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnAutonomousDatabasePropsMixin) validateApplyToParameters(construct constructs.IConstruct) error {
	return nil
}

func (c *jsiiProxy_CfnAutonomousDatabasePropsMixin) validateSupportsParameters(construct constructs.IConstruct) error {
	return nil
}

func validateCfnAutonomousDatabasePropsMixin_IsMixinParameters(x interface{}) error {
	return nil
}

func validateNewCfnAutonomousDatabasePropsMixinParameters(props *CfnAutonomousDatabaseMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) error {
	return nil
}

